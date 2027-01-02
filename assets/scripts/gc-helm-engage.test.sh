#!/usr/bin/env bash
# Hermetic test for the gc-helm `engage` verb.
#
# engage holds a conversation about a bead in a converse sitting: it attaches
# to a live sitting on the bead, or takes the bead's conversation from the
# operator's queue (or one whose sitting's session has closed), or files one,
# then spawns a manual converse-<model> sitting named for the conversation,
# binds the conversation to the sitting's alias with a write guarded on the
# holder it read, and attaches once the reconciler has started it. Pointed at a
# human gate, it takes a bead still waiting on the gate, and the conversation it
# lands on replies to the gate.
#
# Runs the REAL gc-helm.sh (invoked via `sh`, as shipped) with a stubbed `gc` on
# PATH — no live city, Dolt, network, or sessions. Covered:
#   (MODEL, NOARG, FORM-MODEL-BAD) an unknown --model, on the flag-driven path
#             or before the conversation form opens, or a missing bead is
#             refused (exit 2)
#   (CONVID)  engaging a conversation in the queue spawns converse-claude-opus --alias
#             <conversation> --no-attach and binds it to the sitting's alias,
#             guarded on `human`, the holder engage read
#   (NO-KICK) a sitting starts itself from the prompt its launch delivers, so
#             engage sends it no opening turn, on claude-opus and on codex-sol
#   (SUBJECT) engaging a bead takes its conversation from the queue, says so,
#             and offers --reason; a bead with none gets one filed
#   (JOIN-RACE) a conversation another open files in the queue after engage's
#             listing is the one engage takes, through the open it runs
#   (REASON-NEW) --reason files a fresh conversation even when one waits
#   (CONVID-REASON) --reason on an explicit conversation id is refused
#   (LIVE)    a conversation a live sitting holds is attached to, not doubled
#   (LIVE-STORE) the sessions are read from the store (GC_NO_API=1), so a
#             sitting the supervisor's read cache does not list yet is live
#   (PR-HOLD*) a sitting engage starts on a conversation about an open PR holds
#             the PR's merge first, through the anchor's blocks edge onto the
#             conversation, one whose sitting ended included; a live sitting it
#             attaches to, or a subject that is no open PR, adds no edge, and an
#             edge the store refuses starts nothing
#   (GATE-NOREPLY-PR, GATE-NOHOLD) engage pointed at a gate on an open PR
#             writes the hold before the reply, and writes each when the store
#             refuses the other, starting nothing
#   (REUSE-*) a live sitting engage reuses is attached only once it reads
#             active: one still start-pending or creating is waited on and left
#             unattached at the bound, which exits 4, one that ends first is
#             reported with the attach of its conversation, and --no-attach
#             does not wait. (LIVE-BLANK) one listed with no state is live, a
#             create still under way, and is waited on the same way.
#             (REUSE-ASLEEP) one that reads asleep has run and slept, and is
#             attached at once, which wakes it
#   (LEFT)    a conversation whose sitting's session closed is resumed under
#             the same alias, with no bind needed
#   (TWO-TRACKS, UNREAD) a task assigned to human that tracks the bead and
#             another is no conversation engage takes, and a candidate whose
#             own row does not read starts nothing
#   (CLOSED-*) a conversation id that names a closed conversation is said to
#             be closed, with when and the first line of its hand-back after
#             the header, plain or in bold, before any prompt. With no input
#             it starts nothing and names the subject's engage. On a terminal
#             engage goes on as an engage of its subject: Enter files a new
#             conversation whose ask names the closed one, a number takes a
#             listed one, and the model is asked once. A closed subject starts
#             nothing either way, and a conversation that closes while a
#             prompt waits is refused as closed
#   (OPEN-ON-CLOSED-*) an open conversation on a closed subject is engaged,
#             as the conversation form starts it: one in the queue starts its
#             sitting, and one a live sitting holds is returned to
#   (NOT-OPEN-CONV) an id the bead's listing holds as no open conversation has
#             a refusal of its own
#   (CUT-SHORT) a session still holding the alias of a conversation back in
#             the queue is closed first, so the new sitting can take the alias.
#             (CUT-SHORT-OWN) the session whose alias the conversation is bound
#             to holds it, so it is not closed, even when the first listing
#             missed it, and engage attaches it
#   (GATE)    a gate names the one bead waiting on it; the conversation engage
#             lands on — filed, taken from the queue, or live — replies to the
#             gate before any sitting starts; none waiting starts nothing and
#             says why; of two waiting, engage takes the one whose wait on the
#             gate is oldest, and a conversation it files there, a concern's
#             included, is filed with a note naming the other and its ask left
#             the question, while one the bead already has takes that note,
#             once (GATE-TWO, GATE-TWO-NEW),
#             and two engaged --from one of them take that one; a gate that
#             holds the --from bead only through another bead is taken as
#             without --from, and one that no longer holds it starts nothing
#   (WARN)    a second live sitting on the bead, or one replying to a gate the
#             bead waits on, is warned about, never refused
#   (TAKEN, BIND-FAIL, STOMP, NOPERSIST) a bind that misses or does not stick
#             closes the sitting it spawned and overwrites nothing
#   (DISMISSED-*) a conversation a dismiss closes while the sitting spawns, in
#             the queue, filed by engage, or resumed under the same alias or
#             another, fails the bind's status guard or the read with no bind: the
#             sitting is closed, and the conversation stays closed with the
#             holder the dismiss left
#   (ALIAS-*, RACE-CONCURRENT) a spawn refused at the alias spawns nothing and
#             waits for the holder's bind. A conversation bound to the refused
#             alias belongs to the sitting holding it, which engage names, or
#             attaches once it starts, found by its alias while the list does
#             not show it (ALIAS-BOUND, ALIAS-OWN-*); one another alias takes is
#             named (ALIAS-OTHER). Two engages of one conversation spawn once and
#             bind once, and the second names the first one's sitting
#             (RACE-CONCURRENT)
#   (ALIAS-RETRY) an id the runtime refuses as an alias is retried under c-
#   (ATTACH, START-*, NOATTACH-*) the attach waits until the sitting reads
#             active, because an attach that reaches a sitting the reconciler
#             has not started launches it without its prompt. It waits however
#             long the start takes (START-LONG, minutes on a fake clock), and
#             says so when the wait opens, when the state changes, and every
#             30s (START-PROGRESS). One that ends first exits 4 at once, early
#             or late, writes nothing to the conversation, and names the attach
#             of the conversation, which starts a new sitting on it with no bind
#             (START-RERUN); a sitting not yet listed, one listed with no state
#             (START-BLANK), or a listing that fails, is waited through, and one
#             listed closed has ended (START-CLOSED-ROW). A sitting still
#             unstarted at GC_HELM_ENGAGE_WAIT_TIMEOUT, 15 minutes by default
#             (START-BACKSTOP), is left unattached and exits 4, with the attach
#             to run later. (START-INTERRUPT) Ctrl-C stops the wait, leaves the
#             conversation bound and the sitting open, and prints the attach,
#             sending the sitting no opening turn; a hang-up or a
#             TERM stops it the same way (INTERRUPT-HUP, INTERRUPT-TERM).
#   (FORM-ATTACH-*) the conversation form's attach right after its start
#             reaches the sitting the start spawned, while the list does not
#             show it yet or shows it with no state, spawning nothing more and
#             closing nothing
#   (ENDED*, QUEUED-TAB, DETACHED*, UNREAD, ATTACH-FAIL-*) once the attach
#             returns, the conversation says what the tab prints: a closed
#             conversation prints how it closed and the last hand-back recorded
#             on it, its control bytes dropped; one back in the operator's queue
#             prints that hand-back and how to take it up again; one its sitting
#             still holds prints the re-attach command; an unreadable one says
#             the ending is unknown; and a failed attach on a closed or queued
#             conversation reports the ending
#             rather than an attach to retry
#   (WATCH-*) each attach engage makes runs gctk's watch beside it, for the
#             conversation and the session it attaches, while the tab is
#             attached, and stops it once the attach returns; a watch that could
#             not run, or no gctk, is said once the sitting reads ended, and
#             only then, and neither the watch's own output nor the shell's
#             notice of its end reaches the tab
#   (SUSPENDED, CTRL-*) a suspended rig or a down controller refuses first
#   (CITY-*)  a city-store bead, gate or queued conversation, engaged from the
#             city root or a rig's checkout, is held by the converse template's
#             city instance, spawned by its qualified name in the city root,
#             and a conversation it files is filed from there (CITY-FROM-RIG-NEW);
#             a roster with no city instance refuses it, one gc does not answer
#             spawns the bare name there, and (NEWSUBJ-CITY) --new-subject
#             --rig <the city> files in the city store. (RIGCTX, RIG-QUALIFIED)
#             a rig's subject spawns the rig's instance by its qualified name,
#             in the rig's checkout
#   (IA-*)    the interactive prompts: subject, conversation or starter, model,
#             skill
#   (NEWSUBJ*) --new-subject files a subject assigned to human, then its one
#             conversation, and hands the subject to that conversation
#   (SKILL*)  --skill files a new conversation whose ask is the lens brief
#   (HOLD-*)  what holds a bead, read through gctk: an engage of the bead names
#             each open human gate and each bead a person has to clear, with how
#             to engage it, and the PR's own review threads, on stdout, whether
#             it asks nothing or brings a concern of its own, then carries on
#             with the bead's conversation, which answers no gate unasked. One
#             pointed at a gate or a conversation does not read them. A read that
#             does not answer, or no gctk, is said and stops nothing, and with no
#             GCTK_BIN engage reads the gctk the city deployed. (HOLD-REAL) runs
#             the real gctk reader over the fixture of an anchor, its rework and
#             the gate on the rework, and the form's read names a hold by its id.
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SCRIPT="$HERE/gc-helm.sh"
# The gc stub refuses a bd call that names a store by path, as gc does.
export STUB_GC_BD="$HERE/gc-bd.stub.sh"
TMP="$(mktemp -d "${TMPDIR:-/tmp}/gctk-gc-helm-engage-test.XXXXXX")"
trap 'rm -rf "$TMP"' EXIT

# shellcheck source=test-harness.sh
. "$HERE/test-harness.sh"   # its assertions only
PASS=0; FAIL=0

[ -f "$SCRIPT" ] && ok "gc-helm.sh present" || bad "gc-helm.sh missing at $SCRIPT"

mkdir -p "$TMP/bin" "$TMP/state"

# --- gc stub ------------------------------------------------------------------
# One rig (prefix tk). The subject is tk-subj; its conversations are tk-conv
# and tk-conv2, and a conversation engage files is tk-new. Each conversation's
# assignee and status live in $STATE/<id>.assignee and $STATE/<id>.status
# (defaults human and open), so a bind and a later read see what the store
# would. $HAVE_CONV says which conversations track tk-subj: unset or 1 tk-conv,
# 2 tk-conv and tk-conv2, two tk-conv and tk-two, 0 none. tk-two is an older
# task assigned to human that tracks tk-subj and tk-elsewhere, so it is no
# conversation. `bd list --id` answers each named row with its edges, leaving
# out an id in $LIST_DROPS, as a row the store did not return. The gate tk-gate
# is a human gate; the beads waiting on it are $GATE_WAITERS (JSON). The live
# converse sessions are the lines of
# $STATE/live ("<sid> <alias>"), seeded per case from $LIVE_SITTINGS; `session
# close` removes one. Every session call and every mutating bd call is appended
# to $CALLS; reads are not, except the ones a case counts.
{ printf '#!%s\n' "${BASH:-/usr/bin/env bash}"; cat; } > "$TMP/bin/gc" <<'GC'
[ "${1:-}" = bd ] && { "$STUB_GC_BD" refuse "${@:2}" || exit 1; }
SNAME="s-gc-77"
SID="gc-77"
ST="$STATE_DIR"
# The lock is a file the shell creates under noclobber, which opens it with
# O_EXCL, so two concurrent engages see one atomic check-and-write: the alias
# reservation below, and the compare-and-swap of a guarded bd update. mkdir is
# not a lock on every host: the uutils mkdir that Ubuntu 26.04 ships exits 0
# when another process creates the directory between its check and its create.
stub_lock()   { _t=0; until ( set -C; : > "$1" ) 2>/dev/null; do sleep 0.02; _t=$((_t + 1)); [ "$_t" -lt 1500 ] || break; done; }
stub_unlock() { rm -f "$1"; }
asg_of()  { cat "$ST/$1.assignee" 2>/dev/null || printf 'human'; }
stat_of() { cat "$ST/$1.status" 2>/dev/null || printf 'open'; }
subj_of() { cat "$ST/$1.subject" 2>/dev/null || printf 'tk-subj'; }
conv_ids() {
  case "${HAVE_CONV-1}" in
    2) printf 'tk-conv tk-conv2' ;;
    two) printf 'tk-two tk-conv' ;;
    0|"") ;;
    *) printf 'tk-conv' ;;
  esac
}
# conv_row <id> <shape> — a conversation's row, in the `gc bd show` edge shape
# (show) or the `gc bd list` one (list), with the replies-to edges `dep add`
# recorded.
conv_row() {
  _reps=$(awk -v c="$1" '$1 == c {print $2}' "$ST/replies" 2>/dev/null | jq -Rsc '[ split("\n")[] | select(. != "") ]')
  _created="2026-10-01T00:00:00Z"; [ "$1" = tk-conv2 ] && _created="2026-10-02T00:00:00Z"
  _title="an earlier concern"; [ "$1" = tk-conv2 ] && _title="a second concern"
  _also=""
  if [ "$1" = tk-two ]; then _created="2026-09-01T00:00:00Z"; _title="a task about two beads"; _also="tk-elsewhere"; fi
  # $ST/<id>.meta (a JSON object), $ST/<id>.reason and $ST/<id>.closed_at seed
  # the metadata, the close reason and the close time a closed sitting leaves,
  # such as its hand-back, and $ST/<id>.notes holds the notes `bd update
  # --append-notes` has added.
  _meta=$(cat "$ST/$1.meta" 2>/dev/null || true); [ -n "$_meta" ] || _meta='{}'
  jq -n --arg c "$1" --arg a "$(asg_of "$1")" --arg st "$(stat_of "$1")" --arg s "$(subj_of "$1")" \
        --arg t "$_title" --arg cr "$_created" --arg shape "$2" --arg x "$_also" --argjson r "${_reps:-[]}" \
        --argjson md "$_meta" --arg why "$(cat "$ST/$1.reason" 2>/dev/null || true)" \
        --arg cat "$(cat "$ST/$1.closed_at" 2>/dev/null || true)" --arg nt "$(cat "$ST/$1.notes" 2>/dev/null || true)" '
    ([$s] + (if $x == "" then [] else [$x] end)) as $tracked
    | {id:$c, issue_type:"task", status:$st, assignee:$a, title:$t, created_at:$cr, metadata:$md}
    + (if $why == "" then {} else {close_reason:$why} end)
    + (if $cat == "" then {} else {closed_at:$cat} end)
    + (if $nt == "" then {} else {notes:$nt} end)
    + (if $shape == "show"
       then {dependencies:([ $tracked[] | {id:., dependency_type:"tracks"} ] + [ $r[] | {id:., dependency_type:"replies-to"} ])}
       else {dependencies:([ $tracked[] | {issue_id:$c, depends_on_id:., type:"tracks"} ] + [ $r[] | {issue_id:$c, depends_on_id:., type:"replies-to"} ])} end)'
}
# The reads `gctk pr status` makes, under the (HOLD-REAL) wrapper, through the
# ledger's listing of the store `bd where` names, which the rig list it reads
# names as the rig walk: a list of the beads that name
# the anchor answers none, and a list by id answers a row per id, its own edges
# from $WALK_EDGES, a JSON object of each bead's dependency rows, and its fields
# from the row an edge onto it carries there.
if [ -n "${STUB_WALK:-}" ] && [ "$1 ${2:-}" = "bd where" ]; then
  printf '%s\n' '{"path":"/walk/.beads","prefix":"tk"}'
  exit 0
fi
if [ -n "${STUB_WALK:-}" ] && [ "$1 ${2:-}" = "rig list" ]; then
  printf '%s\n' '{"rigs":[{"name":"walk","path":"/walk","prefix":"tk","hq":false}]}'
  exit 0
fi
if [ -n "${STUB_WALK:-}" ] && [ "$1 ${2:-}" = "bd --rig=walk" ] && [ "${3:-}" = list ]; then
  shift 3
  case " $* " in *" anchor_bead="*) echo '[]'; exit 0 ;; esac
  _ids=""
  while [ $# -gt 0 ]; do [ "$1" = --id ] && _ids="${2:-}"; shift; done
  printf '%s' "${WALK_EDGES:-{\}}" | jq -c --arg ids "$_ids" '. as $e
    | ([$e[][]] | map({key: .id, value: del(.dependency_type)}) | from_entries) as $row
    | [$ids | split(",")[] | select(. != "") | . as $id
        | ($row[$id] // {}) + {id: $id, dependencies: [($e[$id] // [])[] | {issue_id: $id, depends_on_id: .id, type: .dependency_type}]}]'
  exit 0
fi
# The reads `gctk conversation handback` makes: `bd where` names the rig's
# store, unless $HANDBACK_STORE_DOWN has it not answer, and a read pinned to
# that store by the rig list's name for it, `bd --rig=<name> <verb>`, is
# answered as the same read unpinned.
if [ "$1 ${2:-}" = "bd where" ]; then
  [ -z "${HANDBACK_STORE_DOWN:-}" ] || { echo "Error: the store did not answer" >&2; exit 1; }
  _wp="$RIG_PATH"; [ -z "${CITY_STORE:-}" ] || _wp="$CITY_PATH"
  printf '{"path":"%s/.beads","prefix":"tk"}\n' "$_wp"
  exit 0
fi
if [ "$1" = bd ]; then
  case "${2:-}" in --rig=*|--city=*) shift 2; set -- bd "$@" ;; esac
fi
case "$1 ${2:-}" in
  "rig list")
    # The HQ row leads, as gc lists it; its running flag is gc's probe of the city
    # controller, injected via $HQ_RUNNING. The rig's suspended/running are
    # injected via $RIG_SUSPENDED/$RIG_RUNNING. Unset means the field is ABSENT (an
    # older gc that does not report it), which the liveness guard reads as unknown
    # and does not refuse on — the default for every case that does not set them.
    # $NO_HQ_ROW drops the HQ row altogether, which reads as unknown the same way.
    # $CITY_STORE gives the city's own row the tk prefix, at $CITY_PATH, and the
    # rig another, so every bead this stub answers is a city-store bead.
    jq -n --arg susp "${RIG_SUSPENDED-}" --arg run "${RIG_RUNNING-}" --arg hq "${HQ_RUNNING-}" \
          --arg nohq "${NO_HQ_ROW-}" --arg city "${CITY_STORE-}" \
      '{rigs:[ (if $nohq != "" then empty
                else {name:"mycity", path:(if $city != "" then env.CITY_PATH else "/nonexistent-city" end),
                      prefix:(if $city != "" then "tk" else "hq" end), hq:true}
                     + (if $hq   != "" then {running:   ($hq   == "true")} else {} end) end),
               ({name:"gc-toolkit", path:(env.RIG_PATH // "/nonexistent-rig"), prefix:(if $city != "" then "rk" else "tk" end), hq:false}
               + (if $susp != "" then {suspended: ($susp == "true")} else {} end)
               + (if $run  != "" then {running:   ($run  == "true")} else {} end)) ]}' ;;
  "status --json")
    # The supervisor-aware controller reading the liveness guard asks before an
    # HQ running=false counts. $STATUS_CONTROLLER sets .controller.running
    # ("true"/"false"); "unknown" is the supervisor that is up but cannot say;
    # "broken" prints something that is not JSON. Unset prints nothing.
    printf 'status --json\n' >> "$CALLS"
    case "${STATUS_CONTROLLER-}" in
      true)    printf '{"controller":{"running":true,"pid":7,"mode":"supervisor"}}\n' ;;
      false)   printf '{"controller":{"running":false,"mode":"supervisor"}}\n'; exit 1 ;;
      unknown) printf '{"controller":{"running":false,"pid":7,"mode":"supervisor","status":"unknown"}}\n' ;;
      broken)  printf 'gc status: not json\n' ;;
    esac ;;
  "session list")
    # The live converse sittings ($STATE/live), plus, once `session new` has
    # spawned one, that sitting's own row, which engage's start wait reads. Its
    # state walks $START_STATES, one entry per listing after the spawn, the last
    # repeating: "active" (the default), start-pending, creating, or a token.
    # "gone" lists no row, the way a listing of open sessions leaves a closed
    # one out; "closed" lists the row closed, as gc lists a closed session;
    # "blank" lists it open with no state, as a sitting just spawned can read
    # while gc answers from the supervisor's read cache; and "broken" fails the
    # listing. $SESSION_LIST_BROKEN fails every listing.
    printf 'session list\n' >> "$CALLS"
    if [ -n "${SESSION_LIST_BROKEN:-}" ]; then echo "session list: data plane down" >&2; exit 1; fi
    _st=""
    if [ -s "$SPAWNED" ]; then
      _n=$(( $(cat "$POLLS" 2>/dev/null || echo 0) + 1 )); printf '%s' "$_n" > "$POLLS"
      set -- ${START_STATES:-active}
      [ "$_n" -le $# ] || _n=$#
      eval "_st=\${$_n}"
      [ "$_st" = broken ] && { echo "session list: data plane down" >&2; exit 1; }
    fi
    # A sitting $STATE/live seeds was created long ago; $ALIAS_HOLDER, the
    # session holding tk-conv's alias that a concurrent engage has just spawned,
    # was created now, as are the sittings the race spawns. $ALIAS_DECOYS adds,
    # ahead of it, an open sitting of ANOTHER conversation whose alias shares the
    # prefix and a CLOSED sitting that once held tk-conv's alias; neither holds
    # it. In the concurrent race the sittings the stub spawned are listed too.
    _spawned=""
    if [ -n "${ALIAS_REGISTRY:-}" ]; then
      for _f in "$ALIAS_REGISTRY"/held.*; do
        [ -f "$_f" ] && _spawned="$_spawned $(cat "$_f")=${_f##*/held.}"
      done
    fi
    # $CACHE_MISSES names sittings $STATE/live seeds that a read without
    # GC_NO_API=1 leaves out, as the supervisor's read cache leaves out a
    # sitting spawned since its last re-scan. A read with it is the store's.
    _live=$(awk -v miss=" ${CACHE_MISSES:-} " -v store="${GC_NO_API:-}" \
      'NF == 2 && (store == "1" || index(miss, " " $1 " ") == 0) {printf "%s=%s ", $1, $2}' "$ST/live" 2>/dev/null)
    _salias="$(cat "$ST/spawned-alias" 2>/dev/null || true)"
    # The sittings $STATE/live seeds read active, unless $LIVE_STATES walks
    # their state, one entry per listing, the last repeating, with the same
    # tokens as $START_STATES: a sitting an earlier engage spawned with
    # --no-attach is live while it waits for the reconciler's launch.
    _lst=active
    if [ -n "${LIVE_STATES:-}" ]; then
      _ln=$(( $(cat "$ST/live-polls" 2>/dev/null || echo 0) + 1 )); printf '%s' "$_ln" > "$ST/live-polls"
      set -- $LIVE_STATES
      [ "$_ln" -le $# ] || _ln=$#
      eval "_lst=\${$_ln}"
    fi
    jq -n --arg live "$_live" --arg st "$_st" --arg sid "$SID" --arg sn "$SNAME" --arg sa "$_salias" \
          --arg holder "${ALIAS_HOLDER:-}" --arg decoys "${ALIAS_DECOYS:-}" --arg spawned "$_spawned" --arg lst "$_lst" \
      '{sessions:([ $live | split(" ")[] | select(. != "" and $lst != "gone") | split("=") | {id:.[0], session_name:("s-" + .[0]), alias:.[1], template:"gc-toolkit/gc-toolkit.converse-claude-opus", state:(if $lst == "blank" then "" else $lst end), closed:($lst == "closed"), created_at:"2026-10-01T00:00:00Z", attached:false} ]
         + (if $st == "" or $st == "gone" then []
            else [{id:$sid, session_name:$sn, alias:$sa, template:"gc-toolkit/gc-toolkit.converse-claude-opus", state:(if $st == "blank" then "" else $st end), closed:($st == "closed")}] end)
         + (if $decoys != "" then [{id:"gc-90", session_name:"s-gc-90", alias:"gc-toolkit/gc-toolkit.tk-conv2x", template:"gc-toolkit/gc-toolkit.converse-claude-opus", state:"active", closed:false},
                                   {id:"gc-91", session_name:"s-gc-91", alias:"gc-toolkit/gc-toolkit.tk-conv", template:"gc-toolkit/gc-toolkit.converse-claude-opus", state:"closed", closed:true}] else [] end)
         + (if $holder != "" then [{id:$holder, session_name:("s-" + $holder), alias:"gc-toolkit/gc-toolkit.tk-conv", template:"gc-toolkit/gc-toolkit.converse-claude-opus", state:"creating", closed:false, created_at:(now | todate)}] else [] end)
         + [ $spawned | split(" ")[] | select(. != "") | split("=") | {id:.[0], session_name:("s-" + .[0]), alias:("gc-toolkit/gc-toolkit." + .[1]), template:"gc-toolkit/gc-toolkit.converse-claude-opus", state:"creating", closed:false, created_at:(now | todate)} ])}' ;;
  "agent list")
    # $ROSTER_BROKEN has gc not answer, a roster engage cannot read.
    [ -z "${ROSTER_BROKEN:-}" ] || { echo "agent list: data plane down" >&2; exit 1; }
    # The import-resolved roster rig_carries_converse reads. Default: gc-toolkit
    # carries converse (base + variants), and so does the city, whose instance
    # of each template Gas City lists with an empty dir and a qualified name of
    # the binding and the name alone. $NO_CONVERSE drops the converse entries;
    # it keeps a proactive entry to prove the guard is converse-specific.
    # $NO_CITY_CONVERSE drops only the city's instances, as a roster from before
    # the templates had one. $STUB_BINDING is the key the city imports the pack
    # under (default gc-toolkit), which Gas City puts in each qualified name.
    if [ -n "${NO_CONVERSE:-}" ]; then
      jq -n --arg b "${STUB_BINDING:-gc-toolkit}" '{agents:[{qualified_name:("gc-toolkit/" + $b + ".proactive"), name:"proactive", dir:"gc-toolkit"}]}'
    else
      jq -n --arg b "${STUB_BINDING:-gc-toolkit}" --arg nocity "${NO_CITY_CONVERSE:-}" '{agents:(
               [ "converse","converse-claude-opus","converse-claude-fable","converse-codex-sol","converse-codex-astra"
                 | {qualified_name:("gc-toolkit/" + $b + "." + .), name:., dir:"gc-toolkit"} ]
               + (if $nocity != "" then []
                  else [ "converse-claude-opus","converse-claude-fable","converse-codex-sol","converse-codex-astra"
                         | {qualified_name:($b + "." + .), name:., dir:""} ] end))}'
    fi ;;
  "bd show")
    id="$3"
    case "$id" in
      tk-conv|tk-conv2|tk-new)
        [ -f "$ST/$id.unread" ] && { echo "bd show: data plane down" >&2; exit 1; }
        # Once a spawn is refused at the alias ($ALIAS_REFUSED exists), the
        # refused engage polls the conversation. The change it waits for lands
        # on the $AFTER_REFUSAL_READS-th read: a concurrent engage's bind
        # ($AFTER_REFUSAL_ASSIGNEE) or a close ($AFTER_REFUSAL_STATUS).
        # $AFTER_REFUSAL_UNREADABLE makes every read after the refusal fail.
        if [ -f "$ALIAS_REFUSED" ]; then
          if [ -n "${AFTER_REFUSAL_UNREADABLE:-}" ]; then echo "bd show: data plane down" >&2; exit 1; fi
          _reads=$(( $(cat "$ALIAS_REFUSED.reads" 2>/dev/null || echo 0) + 1 ))
          printf '%s' "$_reads" > "$ALIAS_REFUSED.reads"
          if [ -n "${AFTER_REFUSAL_READS:-}" ] && [ "$_reads" -ge "$AFTER_REFUSAL_READS" ]; then
            [ -n "${AFTER_REFUSAL_ASSIGNEE:-}" ] && printf '%s' "$AFTER_REFUSAL_ASSIGNEE" > "$ST/$id.assignee"
            [ -n "${AFTER_REFUSAL_STATUS:-}" ] && printf '%s' "$AFTER_REFUSAL_STATUS" > "$ST/$id.status"
          fi
        fi
        jq -c -n --argjson r "$(conv_row "$id" show)" '[$r]' ;;
      tk-gate)
        jq -n '[{id:"tk-gate", title:"Approve the rollout", description:"Gate on the waiting bead.", status:"open", issue_type:"gate", await_type:"human", await_id:"rollout"}]' ;;
      *)
        # $SUBJ_STATUS is the status every other bead reads, open by default,
        # and $SUBJ_META its metadata, none by default. A subject --new-subject
        # created reads its own metadata and assignee instead.
        _md="${SUBJ_META:-"{}"}"; _as=""
        if [ "$id" = "${NEW_SUBJECT_ID:-tk-newsubj}" ] && [ -f "$ST/newsubj.metadata" ]; then
          _md="$(cat "$ST/newsubj.metadata")"; _as="$(cat "$ST/$id.assignee" 2>/dev/null)"
        fi
        jq -n --arg i "$id" --arg t "${SUBJ_TITLE:-the subject under engagement}" --arg st "${SUBJ_STATUS:-open}" \
              --argjson md "$_md" --arg as "$_as" \
          '[{id:$i, title:$t, status:$st, issue_type:"task", priority:2, assignee:$as, metadata:$md}]' ;;
    esac ;;
  "bd list")
    _id=""; _prev=""
    for a in "$@"; do [ "$_prev" = "--id" ] && _id="$a"; _prev="$a"; done
    if [ -n "$_id" ]; then
      _rows='[]'
      for _i in $(printf '%s' "$_id" | tr ',' ' '); do
        case ",${LIST_DROPS:-}," in *",$_i,"*) continue ;; esac
        # $WAITER_ROWS (a JSON object) answers the row it keys, as a bead
        # waiting on a gate, its blocks edge carrying when the wait began.
        if [ -n "${WAITER_ROWS:-}" ] && _w=$(jq -ce --arg i "$_i" '.[$i] // empty' <<< "$WAITER_ROWS"); then
          _rows=$(jq -c --argjson r "$_w" '. + [$r]' <<< "$_rows")
          continue
        fi
        _rows=$(jq -c --argjson r "$(conv_row "$_i" list)" '. + [$r]' <<< "$_rows")
      done
      printf '%s\n' "$_rows"
      exit 0
    fi
    case "$*" in
      *--title-contains*)
        # The subject title search. $SEARCH_HIT injects a matching bead so a
        # search resolves; unset = no match.
        if [ -n "${SEARCH_HIT:-}" ]; then
          jq -n '[{id:"tk-subj", status:"open", issue_type:"task", assignee:"", title:"a searchable subject"}]'
        else printf '[]\n'; fi ;;
      *) printf '[]\n' ;;
    esac ;;
  "bd dep")
    case "$3" in
      list)
        _who="$4"
        case " $* " in
          *" --type tracks "*)
            if [ "$_who" = "${CONV_SUBJECT:-tk-subj}" ]; then
              # $CONV_FILED_AFTER: a concurrent open files tk-conv in the queue
              # once that many listings of the bead's conversations have
              # answered without it.
              _ids=$(conv_ids)
              if [ -n "${CONV_FILED_AFTER:-}" ]; then
                _n=$(( $(cat "$ST/tracks-reads" 2>/dev/null || echo 0) + 1 )); printf '%s' "$_n" > "$ST/tracks-reads"
                [ "$_n" -le "$CONV_FILED_AFTER" ] || _ids="tk-conv"
              fi
              # $CLOSE_AT_TRACKS_READ: a sign-off closes tk-conv just before the
              # listing that many in answers, as one can while the operator sits
              # at a prompt.
              if [ -n "${CLOSE_AT_TRACKS_READ:-}" ]; then
                _cn=$(( $(cat "$ST/close-reads" 2>/dev/null || echo 0) + 1 )); printf '%s' "$_cn" > "$ST/close-reads"
                if [ "$_cn" -ge "$CLOSE_AT_TRACKS_READ" ]; then
                  printf 'closed' > "$ST/tk-conv.status"; printf '2026-11-06T01:02:03Z' > "$ST/tk-conv.closed_at"
                fi
              fi
              _rows='[]'
              for c in $_ids; do
                _rows=$(jq -c --argjson r "$(conv_row "$c" list)" '. + [$r | del(.dependencies) + {dependency_type:"tracks"}]' <<< "$_rows")
              done
              printf '%s\n' "$_rows"
            else printf '[]\n'; fi ;;
          *" --type blocks "*)
            if [ "$_who" = tk-gate ]; then printf '%s\n' "${GATE_WAITERS:-[]}"
            else printf '%s\n' "${BEAD_GATES:-[]}"; fi ;;
          *" --type replies-to "*) printf '%s\n' "${GATE_REPLIES:-[]}" ;;
          *) printf '[]\n' ;;
        esac ;;
      add)
        printf 'bd dep %s\n' "$*" >> "$CALLS"
        case " $* " in
          *" --type blocks "*)
            # HOLD_FAIL refuses the edge that holds an open PR's merge.
            [ -z "${HOLD_FAIL:-}" ] || { echo "Error adding dependency: the store refused it" >&2; exit 1; } ;;
          *)
            # REPLY_FAIL refuses the edge, as a store that will not write it does.
            [ -z "${REPLY_FAIL:-}" ] || { echo "Error adding dependency: the store refused it" >&2; exit 1; }
            printf '%s %s\n' "$4" "$5" >> "$ST/replies" ;;
        esac ;;
      *) printf 'bd dep %s\n' "$*" >> "$CALLS" ;;
    esac ;;
  "session new")
    printf 'session new %s\n' "$*" >> "$CALLS"
    # Record the rig context engage supplies: `gc session new` resolves a bare
    # template through GC_DIR/cwd, so engage must point it at the subject's rig.
    printf 'GC_DIR=%s\n' "${GC_DIR-<unset>}" >> "$CALLS"
    printf 'PWD=%s\n' "$PWD" >> "$CALLS"
    _al=$(printf '%s\n' "$*" | sed -n 's/.* --alias \([^ ]*\).*/\1/p')
    # gc stores the alias qualified as the template it spawned: under the rig
    # for a rig's instance, and by the binding alone for the city's.
    _apre="gc-toolkit/gc-toolkit."; case "${3:-}" in */*) ;; *) _apre="gc-toolkit." ;; esac
    # gascity checks an alias and creates the session holding it inside one
    # city-wide lock, and refuses an alias an open session holds before creating
    # anything, on stderr, with the sentinel "session alias already exists".
    if [ -n "${ALIAS_REGISTRY:-}" ]; then
      # The concurrent race. Each spawn first waits at a barrier until
      # $SPAWN_BARRIER spawns have arrived, so every engage has passed its
      # pre-spawn guards before any reserves; then the alias is checked and
      # taken under one lock. The first spawn holds it; a later one is refused.
      stub_lock "$ALIAS_REGISTRY/lock"
      _arr=$(( $(cat "$ALIAS_REGISTRY/arrivals" 2>/dev/null || echo 0) + 1 ))
      printf '%s' "$_arr" > "$ALIAS_REGISTRY/arrivals"
      stub_unlock "$ALIAS_REGISTRY/lock"
      _i=0
      while [ "$(cat "$ALIAS_REGISTRY/arrivals")" -lt "${SPAWN_BARRIER:-1}" ] && [ "$_i" -lt 600 ]; do sleep 0.05; _i=$((_i + 1)); done
      stub_lock "$ALIAS_REGISTRY/lock"
      if [ -f "$ALIAS_REGISTRY/held.$_al" ]; then
        _holder=$(cat "$ALIAS_REGISTRY/held.$_al")
        stub_unlock "$ALIAS_REGISTRY/lock"
        echo "gc session new: session alias already exists: \"gc-toolkit/gc-toolkit.$_al\" already belongs to $_holder" >&2
        exit 1
      fi
      cat "$ALIAS_REGISTRY/arrivals" > "$ALIAS_REGISTRY/arrivals-at-reserve"
      _sid="gc-$$"
      printf '%s' "$_sid" > "$ALIAS_REGISTRY/held.$_al"
      stub_unlock "$ALIAS_REGISTRY/lock"
      printf 'spawned %s\n' "$_sid" >> "$CALLS"
      jq -n --arg id "$_sid" --arg n "s-$_sid" --arg a "gc-toolkit/gc-toolkit.$_al" '{schema_version:"1", ok:true, session_id:$id, session_name:$n, alias:$a, template:"t", transport:"tmux", work_dir:"/w", deferred_start:true, attached:false}'
      exit 0
    fi
    if [ -n "${ALIAS_HELD:-}" ]; then
      # Scripted: the session $ALIAS_HELD already holds the alias.
      : > "$ALIAS_REFUSED"
      echo "gc session new: session alias already exists: \"gc-toolkit/gc-toolkit.tk-conv\" already belongs to $ALIAS_HELD" >&2
      exit 1
    fi
    if [ -n "${ALIAS_KEEPS:-}" ] && [ -s "$SPAWNED" ] && [ "$(cat "$ST/spawned-alias" 2>/dev/null)" = "gc-toolkit/gc-toolkit.$_al" ]; then
      # $ALIAS_KEEPS: the sitting an earlier spawn made is open and keeps its
      # alias, so a second spawn under that alias is refused, as gascity
      # refuses an alias an open session holds.
      : > "$ALIAS_REFUSED"
      echo "gc session new: session alias already exists: \"gc-toolkit/gc-toolkit.$_al\" already belongs to $(cat "$SPAWNED")" >&2
      exit 1
    fi
    if [ -n "${SPAWN_EMPTY:-}" ]; then
      echo "gc session new: agent \"converse-claude-opus\" not found in city.toml" >&2; jq -n '{ok:true}'
    elif [ -n "${ALIAS_COLLIDE:-}" ] && case "$*" in *"--alias c-"*) false ;; *) true ;; esac; then
      # ValidateAlias refuses an alias matching the session-id syntax (a gascity
      # all-numeric bead id, gc-62297) before any session spawns, wrapping the
      # sentinel "invalid session alias"; only the c- retry passes here.
      echo 'gc session new: invalid session alias: "gc-62297" conflicts with session ID syntax' >&2; jq -n '{ok:true}'
    else
      printf '%s' "$SID" > "$SPAWNED"
      # $DISMISS_ON_SPAWN: a dismiss closes that conversation while the spawn
      # runs, keeping its holder, as bd's close does.
      [ -n "${DISMISS_ON_SPAWN:-}" ] && printf 'closed' > "$ST/$DISMISS_ON_SPAWN.status"
      _qa="$_apre$_al"; [ -n "${SPAWN_NO_ALIAS:-}" ] && _qa=""
      printf '%s' "$_apre$_al" > "$ST/spawned-alias"
      jq -n --arg id "$SID" --arg n "$SNAME" --arg a "$_qa" '{schema_version:"1", ok:true, session_id:$id, session_name:$n, alias:$a, template:"t", transport:"tmux", work_dir:"/w", deferred_start:true, attached:false}'
    fi ;;
  "skill list")
    # The sitting's skill roster engage --skill resolves against; the --agent it
    # was asked about is recorded. Default: review-arch and review-pm, each
    # listed twice the way the live listing repeats a skill the city and the rig
    # both import, beside a core skill. $SKILL_AMBIG adds a second pack's
    # review-arch so the bare name is ambiguous; $SKILL_ROSTER_BROKEN fails the
    # listing, the fail-open path.
    printf 'skill list %s\n' "$*" >> "$CALLS"
    if [ -n "${SKILL_ROSTER_BROKEN:-}" ]; then echo "skill list: data plane down" >&2; exit 1; fi
    jq -n --arg amb "${SKILL_AMBIG:-}" \
      '{schema_version:"1", ok:true, agent:"a", entries:(
          [ "core.gc-work", "gc-toolkit.review-arch", "gc-toolkit.review-arch",
            "gc-toolkit.review-pm", "gc-toolkit.review-pm" ]
          + (if $amb != "" then ["contributing.review-arch"] else [] end)
          | map({name:., source:(split(".")[0]), path:("/skills/" + . + "/SKILL.md")}))}' ;;
  "session attach")
    # The attach returns when the tab's client exits. $ATTACH_ENDS is tk-conv's
    # status by then: closed for a sitting that ended under the tab,
    # in_progress for one the operator detached from, and $ATTACH_HOLDER its
    # assignee, human for one a sitting cut short handed back. $ATTACH_UNREADABLE
    # makes every later read of tk-conv fail, and $ATTACH_FAIL fails the attach
    # itself.
    printf 'session attach %s\n' "$*" >> "$CALLS"
    [ -n "${ATTACH_ENDS:-}" ] && printf '%s' "$ATTACH_ENDS" > "$ST/tk-conv.status"
    [ -n "${ATTACH_HOLDER:-}" ] && printf '%s' "$ATTACH_HOLDER" > "$ST/tk-conv.assignee"
    [ -n "${ATTACH_UNREADABLE:-}" ] && : > "$ST/tk-conv.unread"
    # $ATTACH_SEES_WATCH holds the attach until gctk's watch stand-in runs,
    # and records that it did, as a tab's client is attached while its watch
    # runs.
    if [ -n "${ATTACH_SEES_WATCH:-}" ]; then
      _w=0
      while [ ! -e "$ST/watch.running" ] && [ "$_w" -lt 100 ]; do sleep 0.1; _w=$((_w + 1)); done
      [ -e "$ST/watch.running" ] && printf 'attach saw the watch running\n' >> "$CALLS"
    fi
    [ -n "${ATTACH_FAIL:-}" ] && { echo "gc session attach: session not found" >&2; exit 1; } ;;
  "session close")
    printf 'session close %s\n' "$*" >> "$CALLS"
    [ -n "${CLOSE_STICKS:-}" ] || { awk -v s="$3" '$1 != s' "$ST/live" > "$ST/live.tmp" 2>/dev/null; mv "$ST/live.tmp" "$ST/live" 2>/dev/null || true; } ;;
  "session nudge")
    printf 'session nudge %s\n' "$*" >> "$CALLS" ;;
  "bd update")
    printf 'bd update %s\n' "$*" >> "$CALLS"
    _id="$3"; shift 3
    _ifa_set=0; _ifa=""; _ifs_set=0; _ifs=""; _new_set=0; _new=""; _notes=0
    while [ $# -gt 0 ]; do
      case "$1" in
        --if-assignee) _ifa_set=1; _ifa="${2-}"; shift 2 ;;
        --if-status)   _ifs_set=1; _ifs="${2-}"; shift 2 ;;
        --assignee)    _new_set=1; _new="${2-}"; shift 2 ;;
        --append-notes) _notes=1; _note="${2-}"; shift 2 ;;
        *) shift ;;
      esac
    done
    # bd's --if-assignee and --if-status guards, checked and written under one
    # lock, as the store does: a mismatch writes nothing and exits 13.
    # $RACE_LOST makes the guard lose: another writer took the conversation in
    # the spawn window, recorded as $RACE_WINNER (empty for none) with status
    # $RACE_STATUS. $BIND_FAIL fails it for another reason.
    if [ "$_ifa_set" = 1 ]; then
      if [ -n "${RACE_LOST:-}" ]; then
        printf '%s' "${RACE_WINNER-gc-toolkit/gc-toolkit.tk-conv-elsewhere}" > "$ST/$_id.assignee"
        [ -n "${RACE_STATUS:-}" ] && printf '%s' "$RACE_STATUS" > "$ST/$_id.status"
        exit 13
      fi
      [ -n "${BIND_FAIL:-}" ] && exit 1
      stub_lock "$ST/$_id.lock"
      _cur="$(cat "$ST/$_id.assignee" 2>/dev/null || printf 'human')"
      if [ "$_cur" != "$_ifa" ]; then stub_unlock "$ST/$_id.lock"; exit 13; fi
      if [ "$_ifs_set" = 1 ] && [ "$(stat_of "$_id")" != "$_ifs" ]; then stub_unlock "$ST/$_id.lock"; exit 13; fi
      [ "$_new_set" = 1 ] && printf '%s' "$_new" > "$ST/$_id.assignee"
      stub_unlock "$ST/$_id.lock"
      exit 0
    fi
    [ "$_notes" = 1 ] && printf '%s\n' "$_note" >> "$ST/$_id.notes"
    [ "$_new_set" = 1 ] && printf '%s' "$_new" > "$ST/$_id.assignee"
    exit 0 ;;
  "bd create")
    printf 'bd create %s\n' "$*" >> "$CALLS"
    # open files a conversation (a task that tracks its bead, --deps tracks:);
    # --new-subject creates the SUBJECT bead (with the rig's --rig). The deps tell them
    # apart. $SUBJ_CREATE_FAIL makes the subject create fail.
    case "$*" in
      *"--deps tracks:"*)
        # gc bd takes a create's store from the working directory unless
        # GC_RIG names a bound rig, so where it ran is recorded.
        printf '%s' "$PWD" > "$ST/tk-new.cwd"
        _p=""; for a in "$@"; do
          case "$_p" in
            --deps) printf '%s' "${a#tracks:}" > "$ST/tk-new.subject" ;;
            --assignee) printf '%s' "$a" > "$ST/tk-new.assignee" ;;
            --title) printf '%s' "$a" > "$ST/tk-new.title" ;;
            -d) printf '%s' "$a" > "$ST/tk-new.description" ;;
            --notes) printf '%s\n' "$a" > "$ST/tk-new.notes" ;;
          esac
          _p="$a"
        done
        jq -n '{id:"tk-new"}' ;;
      *)
        _p=""; for a in "$@"; do
          case "$_p" in
            --title) printf '%s' "$a" > "$ST/newsubj.title" ;;
            -d) printf '%s' "$a" > "$ST/newsubj.description" ;;
            --metadata) printf '%s' "$a" > "$ST/newsubj.metadata" ;;
            --assignee) printf '%s' "$a" > "$ST/newsubj.assignee" ;;
          esac
          case "$a" in --rig=*|--city=*) printf '%s' "$a" > "$ST/newsubj.store" ;; esac
          _p="$a"
        done
        if [ -n "${SUBJ_CREATE_FAIL:-}" ]; then jq -n '{error:"store write refused"}'
        else
          # The subject's row reads back what its create wrote, and the update
          # above writes its assignee as it does a conversation's.
          printf '%s' "$(cat "$ST/newsubj.assignee" 2>/dev/null)" > "$ST/${NEW_SUBJECT_ID:-tk-newsubj}.assignee"
          jq -n --arg i "${NEW_SUBJECT_ID:-tk-newsubj}" '{id:$i}'
        fi ;;
    esac ;;
  "bd close")
    printf 'bd close %s\n' "$*" >> "$CALLS" ;;
esac
exit 0
GC
chmod +x "$TMP/bin/gc"

# --- clock stubs --------------------------------------------------------------
# engage's start wait reads the time with `date +%s` and sleeps a second between
# listings. With $FAKE_CLOCK naming a file, `date +%s` prints the epoch second
# the file holds, and a whole-second `sleep N` returns at once and moves that
# clock N times ${FAKE_CLOCK_SCALE:-1} seconds on, so a case can wait minutes in
# a few listings. Without it, and for every other argument, both are the real
# commands.
REAL_DATE=$(command -v date); REAL_SLEEP=$(command -v sleep)
cat > "$TMP/bin/date" <<EOF
#!/bin/sh
if [ -n "\${FAKE_CLOCK:-}" ] && [ "\$*" = "+%s" ]; then cat "\$FAKE_CLOCK"; exit 0; fi
exec "$REAL_DATE" "\$@"
EOF
cat > "$TMP/bin/sleep" <<EOF
#!/bin/sh
[ -n "\${FAKE_CLOCK:-}" ] || exec "$REAL_SLEEP" "\$@"
case "\${1:-}" in ''|*[!0-9]*) exec "$REAL_SLEEP" "\$@" ;; esac
echo \$(( \$(cat "\$FAKE_CLOCK") + \$1 * \${FAKE_CLOCK_SCALE:-1} )) > "\$FAKE_CLOCK"
EOF
chmod +x "$TMP/bin/date" "$TMP/bin/sleep"
# reps <token> <n> — the token n times over, for a START_STATES walk.
reps() { _r=""; _n=0; while [ "$_n" -lt "$2" ]; do _r="$_r $1"; _n=$((_n + 1)); done; printf '%s' "$_r"; }

export PATH="$TMP/bin:$PATH"
export CALLS="$TMP/calls" STATE_DIR="$TMP/state" ALIAS_REFUSED="$TMP/alias-refused"
export SPAWNED="$TMP/spawned" POLLS="$TMP/polls"
# Hermetic: no GC_* or BEADS_* the session exports steers engage. gc-helm.sh
# finds the city root, and the gctk and helm-svc built under it, through
# GC_CITY_PATH, GC_CITY and GC_CITY_ROOT, so an inherited one points a case at
# the live city's binaries.
unset "${!GC_@}" "${!BEADS_@}" 2>/dev/null || true
# The START-BACKSTOP case reads the default bound, and only a case's own prefix
# runs the clock stubs fake or picks the signal an interrupted case sends.
unset GC_HELM_ENGAGE_WAIT_TIMEOUT FAKE_CLOCK FAKE_CLOCK_SCALE INTERRUPT_SIG || true
export TMPDIR="$TMP"

# A fixture agents dir, so the converse-<model> list engage globs is hermetic —
# independent of the repo's live agents/. A bare `converse` is present to prove
# it is EXCLUDED from the model list.
mkdir -p "$TMP/agents/converse-claude-opus" "$TMP/agents/converse-claude-fable" \
         "$TMP/agents/converse-codex-sol" "$TMP/agents/converse-codex-astra" \
         "$TMP/agents/converse"
export GC_HELM_AGENTS_DIR="$TMP/agents"

# The subject rig's checkout. Converse CAPABILITY comes from the resolved roster
# (gc agent list), not a glob of this tree, so these converse-* dirs do not gate
# engage — they stay only as a realistic checkout. $TMP/rig-bare is a checkout
# with NO converse templates but a .beads ledger: the importer case proves
# engage still proceeds from it when the roster registers converse.
mkdir -p "$TMP/rig/agents/converse-claude-opus" "$TMP/rig/agents/converse-claude-fable" \
         "$TMP/rig/agents/converse-codex-sol" "$TMP/rig/.beads" \
         "$TMP/rig-bare" "$TMP/rig-bare/.beads" "$TMP/city/.beads"
export RIG_PATH="$TMP/rig"
# The city root, the city's own row under $CITY_STORE.
export CITY_PATH="$TMP/city"

# gctk, built from this checkout. A hand-back is read through it, and
# gctk-handback runs its `conversation handback` over this suite's gc stub,
# which answers from each conversation's row. It answers no other verb, as a
# missing gctk does not.
ROOT="$(cd "$HERE/../.." && pwd)"
( cd "$ROOT/services/gctk" && go build -buildvcs=false -o "$TMP/gctk" ./cmd/gctk ) >"$TMP/gctk-build.log" 2>&1 \
  || bad "gctk did not build, so no hand-back reads: $(tail -3 "$TMP/gctk-build.log" | tr '\n' ' ')"
{ printf '#!%s\n' "${BASH:-/usr/bin/env bash}"; printf '[ "${1-} ${2-}" = "conversation handback" ] || exit 1\nexec "%s/gctk" "$@"\n' "$TMP"; } > "$TMP/bin/gctk-handback"
chmod +x "$TMP/bin/gctk-handback"

# A recorder standing in for pr-sitting-comment.sh, to prove engage posts
# nothing: the sitting posts the visit's comment once it names its topic, after
# its premise re-check.
cat > "$TMP/rec-psc" <<'REC'
#!/usr/bin/env bash
printf '%s\n' "$*" >> "$REC_PSC_LOG"
REC
chmod +x "$TMP/rec-psc"
export GC_SITTING_COMMENT_TOOL="$TMP/rec-psc" REC_PSC_LOG="$TMP/psc.log"

# reset — a clean store for a case: every conversation in the queue, open, no
# reply, no live sitting but the ones $LIVE_SITTINGS seeds ("<sid>=<alias> ...").
reset() {
    : > "$CALLS"; : > "$SPAWNED"; : > "$POLLS"; : > "$TMP/psc.log"
    rm -f "$ALIAS_REFUSED" "$ALIAS_REFUSED.reads"
    find "${STATE_DIR:?}" -type f \( -name '*.assignee' -o -name '*.status' -o -name '*.subject' -o -name '*.meta' -o -name '*.reason' -o -name '*.closed_at' -o -name '*.notes' -o -name '*.unread' -o -name '*.title' -o -name '*.description' -o -name '*.cwd' -o -name '*.metadata' -o -name '*.db' -o -name spawned-alias -o -name tracks-reads -o -name close-reads -o -name live-polls \) -delete
    printf '1700000000' > "$TMP/clock"
    : > "$STATE_DIR/replies"; : > "$STATE_DIR/live"
    for _l in ${LIVE_SITTINGS:-}; do printf '%s %s\n' "${_l%%=*}" "${_l#*=}" >> "$STATE_DIR/live"; done
    return 0
}
# held <conversation> <assignee> [status] — seed a conversation's holder.
held() { printf '%s' "$2" > "$STATE_DIR/$1.assignee"; printf '%s' "${3:-in_progress}" > "$STATE_DIR/$1.status"; }
asg()  { cat "$STATE_DIR/$1.assignee" 2>/dev/null || printf 'human'; }

# run_engage <bead> [extra-args...] -> RC/OUT/CALLED. stdin is /dev/null so the
# run is non-interactive regardless of the terminal the suite runs from. It does
# not reset the store, so a case can seed a holder first; call reset before it.
run_engage() {
    set +e
    OUT="$(sh "$SCRIPT" engage "$@" </dev/null 2>"$TMP/err")"; RC=$?
    set -e
    OUT="$OUT$(cat "$TMP/err")"
    CALLED="$(cat "$CALLS")"
}

# polls_read — how many listings the start wait has made, 0 before the first.
polls_read() { _p=$(cat "$POLLS" 2>/dev/null || true); printf '%s' "${_p:-0}"; }

# run_engage_interrupted <bead> [extra-args...] — run_engage, with a Ctrl-C sent
# once the start wait has read the sitting twice: SIGINT, or the signal
# $INTERRUPT_SIG names. Job control puts engage in a process group of its own,
# as a terminal puts its foreground job, and the signal goes to that whole
# group, as a terminal's Ctrl-C does. A shell that starts with a signal ignored
# cannot trap it, and a suite started in the background by a shell without job
# control inherits SIGINT ignored, so perl puts the default back for each
# signal a case sends before engage starts. The case's own bound turns a signal
# that never lands into a failure within a minute, not a hang.
run_engage_interrupted() {
    set +e
    set -m
    if command -v perl >/dev/null 2>&1; then
        GC_HELM_ENGAGE_WAIT_TIMEOUT=60 perl -e '$SIG{$_} = "DEFAULT" for qw(INT TERM HUP); exec @ARGV or die "exec: $!\n"' \
            sh "$SCRIPT" engage "$@" </dev/null >"$TMP/out" 2>"$TMP/err" &
    else
        GC_HELM_ENGAGE_WAIT_TIMEOUT=60 sh "$SCRIPT" engage "$@" </dev/null >"$TMP/out" 2>"$TMP/err" &
    fi
    _eng_pid=$!
    set +m
    _w=0
    while [ "$(polls_read)" -lt 2 ] && [ "$_w" -lt 1200 ] && kill -0 "$_eng_pid" 2>/dev/null; do
        sleep 0.05; _w=$((_w + 1))
    done
    kill -"${INTERRUPT_SIG:-INT}" -- "-$_eng_pid" 2>/dev/null
    wait "$_eng_pid"; RC=$?
    set -e
    OUT="$(cat "$TMP/out")$(cat "$TMP/err")"
    CALLED="$(cat "$CALLS")"
}

# run_engage_tty <printf-format-of-input> [args...] -> RC/OUT/CALLED/FORM_ARGV.
# GC_HELM_ASSUME_TTY takes the terminal's path when stdin is a pipe, and
# GC_HELM_FORM_BIN points the conversation form at a stand-in that records the
# argv it was handed, one element per line, in $FORM_ARGV_FILE.
FORM_ARGV_FILE="$TMP/form.argv"
cat > "$TMP/bin/form-stub" <<'FORM'
#!/bin/sh
for a in "$@"; do printf '%s\n' "$a"; done > "$FORM_ARGV_FILE"
echo "form-stub ran"
FORM
chmod +x "$TMP/bin/form-stub"
export FORM_ARGV_FILE
run_engage_tty() {
    _ans="$1"; shift
    rm -f "$FORM_ARGV_FILE"
    set +e
    OUT="$(printf '%b' "$_ans" | GC_HELM_ASSUME_TTY=1 GC_HELM_FORM_BIN="${FORM_BIN:-$TMP/bin/form-stub}" sh "$SCRIPT" engage "$@" 2>"$TMP/err")"; RC=$?
    set -e
    OUT="$OUT$(cat "$TMP/err")"
    CALLED="$(cat "$CALLS")"
    FORM_ARGV="$(cat "$FORM_ARGV_FILE" 2>/dev/null || true)"
}

echo "# argument validation refuses before anything spawns"
reset; run_engage tk-conv --model bogus
eq "$RC" 2 "(MODEL) an unknown --model exits 2"
hasnt "$CALLED" "session new" "(MODEL) …and nothing was spawned"
reset; run_engage ""
eq "$RC" 2 "(NOARG) a missing bead-id exits 2"

echo "# engaging a conversation in the queue spawns a sitting named for it and binds it"
reset; run_engage tk-conv --no-attach
eq "$RC" 0 "(CONVID) engaging a queued conversation exits 0"
has "$CALLED" "session new gc-toolkit/gc-toolkit.converse-claude-opus --alias tk-conv --no-attach --json" "(CONVID) spawns converse-claude-opus --alias <conversation> --no-attach"
eq "$(asg tk-conv)" "gc-toolkit/gc-toolkit.tk-conv" "(BIND) the conversation is assigned to the sitting's qualified alias, the actor its claim runs as"
has "$CALLED" "bd update tk-conv --if-assignee human --if-status open --unset-metadata gc.session_id --unset-metadata gc.session_name --assignee gc-toolkit/gc-toolkit.tk-conv" "(BIND) …guarded on the holder and the status engage read, the operator's queue and open"
# The session pins belong to the assignee and go with it ("The executor
# identity goes with the assignee", services/gctk/internal/cli/lifecycle.go),
# so the bind that changes the assignee drops both in the same guarded write.
bind_write=$(printf '%s\n' "$CALLED" | grep -- '--assignee gc-toolkit/gc-toolkit.tk-conv' || true)
has "$bind_write" "--unset-metadata gc.session_id --unset-metadata gc.session_name" \
    "(BIND-PINS) …and drops any session pin an earlier sitting left, in the same write"
eq "$(cat "$TMP/psc.log")" "" "(CONVID-PRCOMMENT) engage posts no comment on the PR of the bead the conversation tracks"
hasnt "$CALLED" "session nudge" "(NO-KICK) a claude-opus sitting self-starts from its prompt and is not kicked"
hasnt "$OUT" "took the conversation" "(CONVID) an explicit conversation id is not reported as one engage chose"
has "$OUT" "✓ converse-claude-opus on existing conversation tk-conv for tk-subj" "(CONVID) the summary names the conversation and its bead"
hasnt "$OUT" "visit" "(CONVID) engage's words name no visit"

echo "# --model selects the tier"
reset; run_engage tk-conv --model codex-sol --no-attach
has "$CALLED" "session new gc-toolkit/gc-toolkit.converse-codex-sol --alias tk-conv" "(MODELFLAG) --model codex-sol spawns converse-codex-sol"
hasnt "$CALLED" "session nudge" "(NO-KICK) a codex sitting self-starts from its prompt too, and is not kicked"
reset; run_engage tk-conv --model codex-astra --no-attach
has "$CALLED" "session new gc-toolkit/gc-toolkit.converse-codex-astra --alias tk-conv" "(MODELFLAG) --model codex-astra spawns converse-codex-astra"
reset; run_engage tk-conv --model claude-fable --no-attach
has "$CALLED" "session new gc-toolkit/gc-toolkit.converse-claude-fable --alias tk-conv" "(MODELFLAG) --model claude-fable spawns converse-claude-fable"

echo "# engage supplies the subject's rig context so a bare template resolves"
reset
set +e
OUT="$(cd "$TMP" && sh "$SCRIPT" engage tk-conv --no-attach 2>"$TMP/err")"; RC=$?
set -e
CALLED="$(cat "$CALLS")"
eq "$RC" 0 "(RIGCTX) engaging from a non-rig cwd exits 0"
has "$CALLED" "GC_DIR=$TMP/rig" "(RIGCTX) session new runs under the subject's rig via GC_DIR, not the ambient cwd"
has "$CALLED" "PWD=$TMP/rig" "(RIGCTX) …and in the rig's checkout"
has "$CALLED" "session new gc-toolkit/gc-toolkit.converse-claude-opus --alias tk-conv" "(RIG-QUALIFIED) …spawning the rig's instance by its qualified name, since the bare name matches the city's instance too"

echo "# engaging a bead takes its conversation from the queue"
reset; run_engage tk-subj --no-attach
eq "$RC" 0 "(SUBJECT) engaging a bead with a queued conversation exits 0"
hasnt "$CALLED" "bd create" "(SUBJECT) …files nothing"
has "$CALLED" "session new gc-toolkit/gc-toolkit.converse-claude-opus --alias tk-conv --no-attach --json" "(SUBJECT) …and spawns for that conversation"
has "$OUT" 'took the conversation "an earlier concern" already on tk-subj' "(SUBJECT) …saying which conversation it took"
has "$OUT" "engage tk-subj --reason" "(SUBJECT) …and offering --reason to open a fresh one instead"

echo "# a bead with no conversation gets one filed in the queue, then held"
export HAVE_CONV=0
reset; run_engage tk-subj --no-attach
eq "$RC" 0 "(SUBJECT-NONE) engaging a bead with no conversation exits 0"
has "$CALLED" "bd create" "(SUBJECT-NONE) …a conversation is filed"
has "$CALLED" "--deps tracks:tk-subj" "(SUBJECT-NONE) …tracking the bead"
has "$CALLED" "--assignee human" "(SUBJECT-NONE) …in the operator's queue"
has "$CALLED" "session new gc-toolkit/gc-toolkit.converse-claude-opus --alias tk-new" "(SUBJECT-NONE) …then a sitting is spawned named for it"
eq "$(asg tk-new)" "gc-toolkit/gc-toolkit.tk-new" "(SUBJECT-NONE) …and the new conversation is bound to it"
has "$OUT" "✓ converse-claude-opus on new conversation tk-new for tk-subj" "(SUBJECT-NONE) the summary names it new"
hasnt "$OUT" "no session spawned" "(SUBJECT-NONE) open's own success chatter is not repeated"

echo "# a conversation another open files after engage's listing is the one engage takes"
reset; CONV_FILED_AFTER=1 run_engage tk-subj --no-attach
eq "$RC" 0 "(JOIN-RACE) engaging a bead whose conversation another open filed in the meantime exits 0"
hasnt "$CALLED" "bd create" "(JOIN-RACE) …filing no second conversation"
has "$CALLED" "session new gc-toolkit/gc-toolkit.converse-claude-opus --alias tk-conv --no-attach --json" "(JOIN-RACE) …and spawning the sitting for the queued one"
eq "$(asg tk-conv)" "gc-toolkit/gc-toolkit.tk-conv" "(JOIN-RACE) …bound to it"
has "$OUT" "✓ converse-claude-opus on existing conversation tk-conv for tk-subj" "(JOIN-RACE) the summary names it as one that already existed"
unset HAVE_CONV

echo "# --reason files a fresh conversation for a distinct concern, even when one waits"
reset; run_engage tk-subj --reason "a distinct concern" --no-attach
eq "$RC" 0 "(REASON-NEW) engaging a bead with a conversation WITH --reason exits 0"
eq "$(cat "$TMP/psc.log")" "" "(REASON-PRCOMMENT) engage posts nothing on the PR for the new conversation, so the words that opened it never reach the PR"
has "$CALLED" "bd create" "(REASON-NEW) …a NEW conversation is filed"
has "$CALLED" "--title a distinct concern" "(REASON-NEW) …titled with the reason"
has "$CALLED" "-d a distinct concern" "(REASON-NEW) …and asking it"
has "$CALLED" "session new gc-toolkit/gc-toolkit.converse-claude-opus --alias tk-new" "(REASON-NEW) …then a sitting is spawned for it"
hasnt "$OUT" "took the conversation" "(REASON-NEW) …no took-an-existing hint"
reset; run_engage tk-subj --reason "a distinct concern" --model codex-sol --no-attach
has "$CALLED" "-d a distinct concern" "(REASON-CODEX) a codex sitting's new conversation asks the reason too, which the sitting reads at its claim"
hasnt "$CALLED" "session nudge" "(REASON-CODEX) …and no opening turn carries it"

echo "# --reason on an explicit conversation id is refused"
reset; run_engage tk-conv --reason "some reason" --no-attach
eq "$RC" 2 "(CONVID-REASON) --reason with an explicit conversation id exits 2"
hasnt "$CALLED" "session new" "(CONVID-REASON) …nothing is spawned"
hasnt "$CALLED" "bd create" "(CONVID-REASON) …and nothing filed"
has "$OUT" "--reason" "(CONVID-REASON) …the message explains the flag conflict"

echo "# a conversation a live sitting holds is attached to, not doubled"
export LIVE_SITTINGS="gc-50=gc-toolkit/gc-toolkit.tk-conv"
reset; held tk-conv gc-toolkit/gc-toolkit.tk-conv
run_engage tk-subj --no-attach
eq "$RC" 0 "(LIVE) engaging a bead whose conversation a live sitting holds exits 0"
hasnt "$CALLED" "session new" "(LIVE) …spawning no second sitting"
hasnt "$CALLED" "bd update" "(LIVE) …and binding nothing"
has "$OUT" "the live sitting gc-50 holds conversation tk-conv for tk-subj" "(LIVE) …naming the live sitting"
has "$OUT" "gc session attach gc-50" "(LIVE) …and how to attach to it"
hasnt "$CALLED" "session attach" "(LIVE) --no-attach attaches nothing"
reset; held tk-conv gc-toolkit/gc-toolkit.tk-conv
run_engage tk-subj
has "$CALLED" "session attach gc-50" "(LIVE-ATTACH) the default attaches the operator to the live sitting"
hasnt "$OUT" "waiting for the reconciler" "(LIVE-ATTACH) …a started one at once, with no wait announced"
reset; held tk-conv gc-toolkit/gc-toolkit.tk-conv
SUBJ_META='{"merge_result":"pull_request_pending"}' run_engage tk-subj --no-attach
eq "$RC" 0 "(PR-HOLD-LIVE) attaching to a live sitting on an open PR exits 0"
hasnt "$CALLED" "--type blocks" "(PR-HOLD-LIVE) …and adds no edge: the live sitting keeps the hold as it left it"
unset LIVE_SITTINGS

echo "# a sitting the supervisor's read cache does not list yet is live, as the store lists it"
# gc-60 was just spawned and tk-conv bound to it. Engage reads the sessions
# from the store, which lists gc-60, while the cache does not yet.
export LIVE_SITTINGS="gc-60=gc-toolkit/gc-toolkit.tk-conv" CACHE_MISSES=gc-60
reset; held tk-conv gc-toolkit/gc-toolkit.tk-conv open
run_engage tk-subj --no-attach
eq "$RC" 0 "(LIVE-STORE) engaging a conversation whose sitting the cache does not list yet exits 0"
hasnt "$CALLED" "session new" "(LIVE-STORE) …spawning no second sitting"
has "$OUT" "the live sitting gc-60 holds conversation tk-conv for tk-subj" "(LIVE-STORE) …naming the sitting the store lists as live"
unset LIVE_SITTINGS CACHE_MISSES

echo "# a sitting engage starts on an open PR holds the PR's merge first"
reset; SUBJ_META='{"merge_result":"pull_request_pending"}' run_engage tk-conv --no-attach
eq "$RC" 0 "(PR-HOLD) engaging a queued conversation on an open PR's anchor exits 0"
has "$CALLED" "bd dep bd dep add tk-subj tk-conv --type blocks" \
    "(PR-HOLD) …holding the PR's merge through the anchor's blocks edge onto the conversation"
HOLD_AT=$(printf '%s\n' "$CALLED" | grep -n '^bd dep bd dep add tk-subj tk-conv --type blocks' | head -1 | cut -d: -f1 || true)
SPAWN_AT=$(printf '%s\n' "$CALLED" | grep -n '^session new ' | head -1 | cut -d: -f1 || true)
[ -n "$HOLD_AT" ] && [ -n "$SPAWN_AT" ] && [ "$HOLD_AT" -lt "$SPAWN_AT" ] \
    && ok "(PR-HOLD) …before the sitting starts" \
    || bad "(PR-HOLD) …before the sitting starts (hold at ${HOLD_AT:-none}, spawn at ${SPAWN_AT:-none})"
has "$OUT" "conversation tk-conv holds the merge of the PR of tk-subj until it closes" "(PR-HOLD) …and engage says so"
reset; SUBJ_META='{"task_kind":"review","anchor_bead":"tk-other"}' run_engage tk-conv --no-attach
hasnt "$CALLED" "--type blocks" "(PR-HOLD-NOT-PR) a subject whose anchor is no open PR adds no edge"
reset; run_engage tk-conv --no-attach
hasnt "$CALLED" "--type blocks" "(PR-HOLD-NOT-PR) …and neither does a subject that is no anchor"
reset; HOLD_FAIL=1 SUBJ_META='{"merge_result":"pull_request_pending"}' run_engage tk-conv --no-attach
eq "$RC" 4 "(PR-HOLD-FAIL) a hold that does not land exits 4"
has "$OUT" "nothing spawned, because the sitting would talk while the PR could merge" "(PR-HOLD-FAIL) …saying why nothing spawned"
hasnt "$CALLED" "session new" "(PR-HOLD-FAIL) …and starts no sitting"
# A conversation whose sitting's session has ended, as one whose sitting lifted
# the hold leaves it, gets the hold back when engage starts its next sitting.
reset; held tk-conv gc-toolkit/gc-toolkit.tk-conv
SUBJ_META='{"merge_result":"pull_request_pending"}' run_engage tk-conv --no-attach
eq "$RC" 0 "(PR-HOLD-ENDED) engaging a conversation whose sitting ended exits 0"
has "$CALLED" "bd dep bd dep add tk-subj tk-conv --type blocks" "(PR-HOLD-ENDED) …and the new sitting holds the merge again"
has "$CALLED" "session new gc-toolkit/gc-toolkit.converse-claude-opus --alias tk-conv" "(PR-HOLD-ENDED) …starting a sitting of its own"
export LIVE_SITTINGS="gc-50=gc-toolkit/gc-toolkit.tk-conv"

echo "# a live sitting engage reuses is attached only once the reconciler has started it"
# A sitting is live from the spawn that created it, so one an earlier
# `engage --no-attach` spawned can still read start-pending or creating when
# another engage reuses it. An attach then would launch it from its stored
# command without the converse prompt, so the reuse waits as a new sitting's
# attach does.
reset; held tk-conv gc-toolkit/gc-toolkit.tk-conv
GC_HELM_ENGAGE_WAIT_TIMEOUT=2 LIVE_STATES="start-pending" run_engage tk-subj
eq "$RC" 4 "(REUSE-PENDING) reusing a live sitting that does not start within the wait exits 4: the engage put no sitting in front of the operator"
hasnt "$CALLED" "session attach" "(REUSE-PENDING) …and is NOT attached, since the attach would launch it without its prompt"
hasnt "$CALLED" "session new" "(REUSE-PENDING) …spawning no second sitting"
has "$OUT" "has not started s-gc-50 after 2s" "(REUSE-PENDING) …saying the reconciler has not started it"
has "$OUT" "start-pending" "(REUSE-PENDING) …naming the state it last read"
has "$OUT" "Attach once it reads active there: gc session attach gc-50" "(REUSE-PENDING) …and giving the attach to run once it is up"
reset; held tk-conv gc-toolkit/gc-toolkit.tk-conv
GC_HELM_ENGAGE_WAIT_TIMEOUT=2 LIVE_STATES="creating" run_engage tk-subj
hasnt "$CALLED" "session attach" "(REUSE-CREATING) a reused sitting still creating is not attached either"
has "$OUT" "creating" "(REUSE-CREATING) …naming the state it last read"
reset; held tk-conv gc-toolkit/gc-toolkit.tk-conv
LIVE_STATES="start-pending start-pending start-pending start-pending start-pending active" run_engage tk-subj
eq "$RC" 0 "(REUSE-WAIT) reusing a live sitting that starts during the wait exits 0"
has "$OUT" "waiting for the reconciler to start s-gc-50" "(REUSE-WAIT) …announcing the wait"
last_poll=$(printf '%s\n' "$CALLED" | grep -n '^session list' | tail -1 | cut -d: -f1 || true)
attach_line=$(printf '%s\n' "$CALLED" | grep -n '^session attach' | head -1 | cut -d: -f1 || true)
if [ -n "$last_poll" ] && [ -n "$attach_line" ] && [ "$last_poll" -lt "$attach_line" ]; then
  ok "(REUSE-WAIT) …and attaching only after the listing that reads it active"
else
  bad "(REUSE-WAIT) expected the last listing (line ${last_poll:-none}) before the attach (line ${attach_line:-none})"
fi
reset; held tk-conv gc-toolkit/gc-toolkit.tk-conv
GC_HELM_ENGAGE_WAIT_TIMEOUT=60 LIVE_STATES="start-pending start-pending start-pending start-pending gone" run_engage tk-subj
eq "$RC" 4 "(REUSE-ENDED) a reused sitting that ends before it starts exits 4"
hasnt "$CALLED" "session attach" "(REUSE-ENDED) …without attaching"
has "$OUT" "ended before the reconciler started it" "(REUSE-ENDED) …saying it ended"
has "$OUT" "Re-run to start a new sitting on conversation tk-conv: gc-helm attach tk-conv" "(REUSE-ENDED) …and naming the attach of its conversation, as a new sitting's failed start does"
hasnt "$CALLED" "bd update" "(REUSE-ENDED) …writing nothing to the conversation"
# A sitting that has run and slept, such as one staying for the return of the
# work it sent, is attached at once: the attach wakes it with its thread and
# delivers its prompt again.
reset; held tk-conv gc-toolkit/gc-toolkit.tk-conv
GC_HELM_ENGAGE_WAIT_TIMEOUT=2 LIVE_STATES="asleep" run_engage tk-subj
eq "$RC" 0 "(REUSE-ASLEEP) reusing a live sitting that reads asleep exits 0"
has "$CALLED" "session attach gc-50" "(REUSE-ASLEEP) …attaching to it, which wakes it"
hasnt "$OUT" "waiting for the reconciler" "(REUSE-ASLEEP) …without waiting for a start"
hasnt "$CALLED" "session new" "(REUSE-ASLEEP) …and spawning no second sitting"
reset; held tk-conv gc-toolkit/gc-toolkit.tk-conv
GC_HELM_ENGAGE_WAIT_TIMEOUT=60 LIVE_STATES="start-pending" run_engage tk-subj --no-attach
eq "$RC" 0 "(REUSE-NOATTACH) --no-attach on a reused unstarted sitting exits 0"
hasnt "$OUT" "waiting for the reconciler" "(REUSE-NOATTACH) …without waiting, since it attaches nothing"
hasnt "$CALLED" "session attach" "(REUSE-NOATTACH) …and attaches nothing"

reset; held tk-conv gc-toolkit/gc-toolkit.tk-conv
FAKE_CLOCK="$TMP/clock" LIVE_STATES="blank blank blank blank active" run_engage tk-subj
eq "$RC" 0 "(LIVE-BLANK) a conversation whose sitting is listed with no state reads live, and the engage exits 0"
hasnt "$CALLED" "session new" "(LIVE-BLANK) …spawning no second sitting"
has "$CALLED" "session attach gc-50" "(LIVE-BLANK) …attaching the sitting once it reads active"
has "$OUT" "waiting for the reconciler to start s-gc-50 (it is listed with no state yet)" "(LIVE-BLANK) …saying what the listing showed"

reset; held tk-conv gc-toolkit/gc-toolkit.tk-conv
run_engage tk-subj --reason "another angle" --no-attach
eq "$RC" 0 "(LIVE-CONCERN) a concern beside a live sitting still files its own conversation"
has "$CALLED" "session new gc-toolkit/gc-toolkit.converse-claude-opus --alias tk-new" "(LIVE-CONCERN) …and spawns its own sitting"
has "$OUT" "warning: another live sitting is on tk-subj already — conversation tk-conv" "(WARN-LIVE) …warning of the live sitting beside it, not refusing"
unset LIVE_SITTINGS

echo "# a conversation whose sitting's session closed is resumed under the same alias"
# A closed session does not reserve its alias, so a new session under it takes
# the in-progress conversation as its own: no bind is needed.
reset; held tk-conv gc-toolkit/gc-toolkit.tk-conv
run_engage tk-subj --no-attach
eq "$RC" 0 "(LEFT) engaging a conversation left by a closed session exits 0"
has "$CALLED" "session new gc-toolkit/gc-toolkit.converse-claude-opus --alias tk-conv" "(LEFT) …spawning a new sitting under the same alias"
hasnt "$CALLED" "bd update" "(LEFT) …with no bind, since it is already assigned to that alias"
eq "$(asg tk-conv)" "gc-toolkit/gc-toolkit.tk-conv" "(LEFT) …and the conversation stays assigned to the alias"

echo "# a session still holding the alias of a conversation back in the queue is closed first"
# A sitting cut short hands its conversation back to the queue and drains,
# which leaves its session open until the core reaper closes it a day later. A
# session that is not closed keeps its alias, so engage closes it and reads it
# gone before spawning under the alias.
export LIVE_SITTINGS="gc-60=gc-toolkit/gc-toolkit.tk-conv"
reset; run_engage tk-subj --no-attach
eq "$RC" 0 "(CUT-SHORT) engaging a queued conversation beside its old session exits 0"
has "$CALLED" "session close gc-60" "(CUT-SHORT) …closing the old session that holds the alias"
case "$CALLED" in
  *"session close gc-60"*"session new gc-toolkit/gc-toolkit.converse-claude-opus --alias tk-conv"*) ok "(CUT-SHORT) …before spawning under it" ;;
  *) bad "(CUT-SHORT) the close should precede the spawn (calls: $CALLED)" ;;
esac
reset; CLOSE_STICKS=1 run_engage tk-subj --no-attach
eq "$RC" 4 "(CUT-SHORT-STUCK) an old session that will not close exits 4"
hasnt "$CALLED" "session new" "(CUT-SHORT-STUCK) …spawning nothing"
has "$OUT" "gc session close gc-60" "(CUT-SHORT-STUCK) …and naming the session to close by hand"
unset LIVE_SITTINGS

echo "# the session a conversation is bound to is not closed as cut short, even when the first listing missed it"
# Should the listing engage chose by miss the sitting that holds the
# conversation, the conversation, bound to that sitting's alias, is still the
# sitting's, so the session is no sitting cut short: engage closes nothing, and
# the spawn its alias refuses hands engage that sitting to attach.
export LIVE_SITTINGS="gc-60=gc-toolkit/gc-toolkit.tk-conv" ALIAS_HELD=gc-60
reset; held tk-conv gc-toolkit/gc-toolkit.tk-conv
FAKE_CLOCK="$TMP/clock" GC_HELM_ENGAGE_WAIT_TIMEOUT=60 LIVE_STATES="gone active" run_engage tk-subj
eq "$RC" 0 "(CUT-SHORT-OWN) engaging a conversation whose sitting the first listing missed exits 0"
hasnt "$CALLED" "session close" "(CUT-SHORT-OWN) …closing nothing, not the sitting the conversation is bound to"
has "$CALLED" "session attach gc-60" "(CUT-SHORT-OWN) …and attaching that sitting"
hasnt "$CALLED" "bd update" "(CUT-SHORT-OWN) …writing nothing to the conversation"
unset LIVE_SITTINGS ALIAS_HELD

# closed_conv <id> — seed a conversation its sitting's sign-off closed: still
# held by the sitting's alias, closed at a known time, and carrying the
# hand-back the sign-off recorded, a header naming the subject and then the body.
closed_conv() {
    printf 'gc-toolkit/gc-toolkit.%s' "$1" > "$STATE_DIR/$1.assignee"
    printf 'closed' > "$STATE_DIR/$1.status"
    printf '2026-11-05T06:53:09Z' > "$STATE_DIR/$1.closed_at"
    jq -n '{"gc.handback": "tk-subj — the subject under engagement\n\nSettled: the rewording rides the queued rework.\nNothing further is owed here."}' > "$STATE_DIR/$1.meta"
}

echo "# a closed conversation is said to be closed before any prompt, and asked nothing, engage starts nothing"
export GCTK_BIN="$TMP/bin/gctk-handback"
reset; closed_conv tk-conv
run_engage tk-conv --no-attach
eq "$RC" 4 "(CLOSED-NOINPUT) engaging a closed conversation with no input exits 4"
has "$OUT" "tk-conv closed at 2026-11-05T06:53:09Z" "(CLOSED-NOINPUT) …saying it closed, and when"
has "$OUT" 'its hand-back reads "Settled: the rewording rides the queued rework."' "(CLOSED-NOINPUT) …and the first line of its hand-back after the header"
has "$OUT" "engage its subject to open a fresh one: gc-helm engage tk-subj" "(CLOSED-NOINPUT) …naming the subject's engage"
hasnt "$OUT" "is not an open conversation" "(CLOSED-NOINPUT) …which is not the refusal of an id that is no open conversation"
hasnt "$CALLED" "bd update" "(CLOSED-NOINPUT) …writing nothing"
hasnt "$CALLED" "bd create" "(CLOSED-NOINPUT) …filing nothing"
hasnt "$CALLED" "session new" "(CLOSED-NOINPUT) …and starting no sitting"
reset; closed_conv tk-conv
jq -n '{"gc.handback": "**tk-subj — the subject under engagement**\n\nSettled: the rewording rides the queued rework."}' > "$STATE_DIR/tk-conv.meta"
run_engage tk-conv --no-attach
has "$OUT" 'its hand-back reads "Settled: the rewording rides the queued rework."' "(CLOSED-BOLD) a header set in bold gives way to the line after it as well"
hasnt "$OUT" 'reads "**' "(CLOSED-BOLD) …so the header is not the line engage prints"
reset; closed_conv tk-conv
jq -n '{"gc.handback": "Settled with no header.\nNothing further is owed here."}' > "$STATE_DIR/tk-conv.meta"
run_engage tk-conv --no-attach
has "$OUT" 'its hand-back reads "Settled with no header."' "(CLOSED-NOHEADER) a hand-back with no header shows its first line"
reset; closed_conv tk-conv
HANDBACK_STORE_DOWN=1 run_engage tk-conv --no-attach
eq "$RC" 4 "(CLOSED-UNREAD) a closed conversation whose hand-back does not read is refused all the same"
has "$OUT" "tk-conv closed at 2026-11-05T06:53:09Z, and its hand-back could not be read" "(CLOSED-UNREAD) …saying it closed, and that its hand-back did not read"
unset GCTK_BIN
reset; closed_conv tk-conv
run_engage_tty '1\n\n\n' tk-conv --no-input --no-attach
eq "$RC" 4 "(CLOSED-NOPROMPT) the same refusal on a terminal with --no-input exits 4"
has "$OUT" "tk-conv closed at 2026-11-05T06:53:09Z" "(CLOSED-NOPROMPT) …saying it closed"
hasnt "$OUT" "›" "(CLOSED-NOPROMPT) …with no prompt before it"

echo "# a closed conversation on a closed subject starts nothing"
reset; closed_conv tk-conv
SUBJ_STATUS=closed run_engage tk-conv --no-attach
eq "$RC" 4 "(CLOSED-SUBJECT) a closed conversation on a closed subject exits 4"
has "$OUT" "tk-conv closed at 2026-11-05T06:53:09Z" "(CLOSED-SUBJECT) …saying the conversation closed"
has "$OUT" "Its subject tk-subj is closed too" "(CLOSED-SUBJECT) …and that its subject is closed too"
hasnt "$OUT" "gc-helm engage tk-subj" "(CLOSED-SUBJECT) …naming no engage of a subject that takes no new conversation"
hasnt "$CALLED" "bd create" "(CLOSED-SUBJECT) …filing nothing"

echo "# an open conversation on a closed subject is engaged, as the conversation form starts it"
reset; SUBJ_STATUS=closed run_engage tk-conv --no-input --no-attach
eq "$RC" 0 "(OPEN-ON-CLOSED-QUEUE) a conversation in the queue on a closed subject exits 0"
has "$CALLED" "session new" "(OPEN-ON-CLOSED-QUEUE) …starting its sitting"
hasnt "$CALLED" "bd create" "(OPEN-ON-CLOSED-QUEUE) …filing nothing"
export LIVE_SITTINGS="gc-50=gc-toolkit/gc-toolkit.tk-conv"
reset; held tk-conv gc-toolkit/gc-toolkit.tk-conv
SUBJ_STATUS=closed run_engage tk-conv --no-input --no-attach
eq "$RC" 0 "(OPEN-ON-CLOSED-LIVE) one a live sitting holds exits 0"
has "$OUT" "the live sitting gc-50 holds conversation tk-conv for tk-subj" "(OPEN-ON-CLOSED-LIVE) …naming the live sitting to return to"
hasnt "$CALLED" "session new" "(OPEN-ON-CLOSED-LIVE) …spawning no second sitting"
unset LIVE_SITTINGS

echo "# an id that is no open conversation about the bead keeps a refusal of its own"
export HAVE_CONV=0
reset; run_engage tk-conv --no-attach
eq "$RC" 4 "(NOT-OPEN-CONV) a conversation the bead's listing does not hold exits 4"
has "$OUT" "tk-conv is not an open conversation about tk-subj" "(NOT-OPEN-CONV) …saying it is no open conversation about the bead"
hasnt "$OUT" "closed" "(NOT-OPEN-CONV) …and nothing of a close, which it never read"
hasnt "$CALLED" "session new" "(NOT-OPEN-CONV) …and starting no sitting"
unset HAVE_CONV

echo "# engage pointed at a gate takes the one bead still waiting on it, and the conversation replies to the gate"
export GATE_WAITERS='[{"id":"tk-subj","status":"open","dependency_type":"blocks"},{"id":"tk-done","status":"closed","dependency_type":"blocks"}]'
reset; run_engage tk-gate --no-attach
eq "$RC" 0 "(GATE) engaging a gate with one open bead waiting on it exits 0"
has "$OUT" "tk-gate is a gate about tk-subj" "(GATE) …saying which bead it takes"
has "$CALLED" "bd dep bd dep add tk-conv tk-gate --type replies-to" "(GATE-REPLY-QUEUE) the conversation taken from the queue replies to the gate"
case "$CALLED" in
  *"--type replies-to"*"session new"*) ok "(GATE-REPLY-QUEUE) …before the sitting starts" ;;
  *) bad "(GATE-REPLY-QUEUE) the reply should precede the spawn (calls: $CALLED)" ;;
esac
has "$OUT" "conversation tk-conv for tk-subj" "(GATE) …and the sitting holds tk-subj's conversation"
hasnt "$CALLED" "--append-notes" "(GATE) …noting no other bead, since none waits on the gate"
export HAVE_CONV=0
reset; run_engage tk-gate --no-attach
eq "$RC" 0 "(GATE-NEW) a gate whose bead has no conversation exits 0"
has "$CALLED" "--deps tracks:tk-subj" "(GATE-NEW) …filing a conversation that tracks the waiting bead, never the gate"
hasnt "$CALLED" "--deps tracks:tk-gate" "(GATE-NEW) …no conversation tracks the gate"
has "$CALLED" "--title Approve the rollout" "(GATE-NEW) …titled with what the gate asks"
has "$CALLED" "bd dep bd dep add tk-new tk-gate --type replies-to" "(GATE-REPLY-NEW) …and the conversation it filed replies to the gate"
unset HAVE_CONV
export LIVE_SITTINGS="gc-50=gc-toolkit/gc-toolkit.tk-conv"
reset; held tk-conv gc-toolkit/gc-toolkit.tk-conv
run_engage tk-gate --no-attach
eq "$RC" 0 "(GATE-LIVE) a gate whose bead a live sitting holds exits 0"
has "$CALLED" "bd dep bd dep add tk-conv tk-gate --type replies-to" "(GATE-REPLY-LIVE) the live sitting's conversation replies to the gate"
hasnt "$CALLED" "session new" "(GATE-LIVE) …and engage attaches to it rather than spawning"
unset LIVE_SITTINGS
reset; REPLY_FAIL=1 run_engage tk-gate --no-attach
eq "$RC" 4 "(GATE-NOREPLY) a reply the store refuses exits 4"
hasnt "$CALLED" "session new" "(GATE-NOREPLY) …starting no sitting that would not know its gate"
has "$OUT" "gc bd dep add tk-conv tk-gate --type replies-to" "(GATE-NOREPLY) …and naming the edge to add by hand"
reset; REPLY_FAIL=1 SUBJ_META='{"merge_result":"pull_request_pending"}' run_engage tk-gate --no-attach
eq "$RC" 4 "(GATE-NOREPLY-PR) a reply the store refuses on a conversation about an open PR exits 4"
has "$CALLED" "bd dep bd dep add tk-subj tk-conv --type blocks" "(GATE-NOREPLY-PR) …having held the PR's merge all the same"
case "$CALLED" in
  *"--type blocks"*"--type replies-to"*) ok "(GATE-NOREPLY-PR) …with the hold written before the reply" ;;
  *) bad "(GATE-NOREPLY-PR) the hold should precede the reply (calls: $CALLED)" ;;
esac
hasnt "$CALLED" "session new" "(GATE-NOREPLY-PR) …and starting no sitting"
reset; HOLD_FAIL=1 SUBJ_META='{"merge_result":"pull_request_pending"}' run_engage tk-gate --no-attach
eq "$RC" 4 "(GATE-NOHOLD) a hold the store refuses on a conversation pointed at a gate exits 4"
has "$CALLED" "bd dep bd dep add tk-conv tk-gate --type replies-to" \
    "(GATE-NOHOLD) …having written the reply all the same, which re-engaging the conversation would not write"
has "$OUT" "nothing spawned, because the sitting would talk while the PR could merge" "(GATE-NOHOLD) …saying why nothing spawned"
hasnt "$CALLED" "session new" "(GATE-NOHOLD) …and starting no sitting"

echo "# a gate two open beads wait on is about the one whose wait on it is oldest"
# tk-subj's edge onto the gate is the older one, though its id sorts after tk-child's.
export GATE_WAITERS='[{"id":"tk-subj","status":"open"},{"id":"tk-child","status":"in_progress"}]'
export WAITER_ROWS='{
  "tk-subj":  {"id":"tk-subj","issue_type":"task","status":"open","dependencies":[{"issue_id":"tk-subj","depends_on_id":"tk-gate","type":"blocks","created_at":"2026-11-01T11:35:20Z"}]},
  "tk-child": {"id":"tk-child","issue_type":"task","status":"in_progress","dependencies":[{"issue_id":"tk-child","depends_on_id":"tk-gate","type":"blocks","created_at":"2026-11-06T07:42:23Z"}]}}'
reset; run_engage tk-gate --no-attach
eq "$RC" 0 "(GATE-TWO) a gate two open beads wait on, engaged from nothing, exits 0"
has "$OUT" "tk-gate is a gate about tk-subj and tk-child — engaging tk-subj, which has waited on it longest" "(GATE-TWO) …taking the bead whose wait on it is oldest, and saying so"
has "$CALLED" "bd dep bd dep add tk-conv tk-gate --type replies-to" "(GATE-TWO) …landing on its conversation, which replies to the gate"
has "$CALLED" "bd update tk-conv --append-notes Gate tk-gate also holds tk-child, which waits on the same answer." "(GATE-TWO) …and takes a note naming the other bead the gate holds"
has "$CALLED" "session new gc-toolkit/gc-toolkit.converse-claude-opus --alias tk-conv" "(GATE-TWO) …and starting its sitting"
reset; printf '%s\n' "Gate tk-gate also holds tk-child, which waits on the same answer." > "$STATE_DIR/tk-conv.notes"
run_engage tk-gate --no-attach
eq "$RC" 0 "(GATE-TWO) the gate engaged again exits 0"
hasnt "$CALLED" "--append-notes" "(GATE-TWO) …noting nothing its conversation already carries"
export HAVE_CONV=0
reset; run_engage tk-gate --no-input --no-attach
eq "$RC" 0 "(GATE-TWO-NEW) the gate engaged while that bead has no conversation exits 0"
has "$CALLED" "--deps tracks:tk-subj" "(GATE-TWO-NEW) …filing one on that bead"
eq "$(cat "$STATE_DIR/tk-new.notes")" "Gate tk-gate also holds tk-child, which waits on the same answer." "(GATE-TWO-NEW) …filed with a note naming the other bead the gate holds"
eq "$(cat "$STATE_DIR/tk-new.description")" "$(printf 'Answer the human gate tk-gate on tk-subj: Approve the rollout.\n\nGate on the waiting bead.')" "(GATE-TWO-NEW) …its ask what the gate asks, and only that"
hasnt "$CALLED" "--append-notes" "(GATE-TWO-NEW) …and no note repeating it"
reset; run_engage tk-gate --reason "is the wording right?" --no-input --no-attach
eq "$RC" 0 "(GATE-TWO-NEW) a concern engaged on the gate exits 0"
has "$CALLED" "--deps tracks:tk-subj" "(GATE-TWO-NEW) …filing its conversation on that bead"
eq "$(cat "$STATE_DIR/tk-new.description")" "is the wording right?" "(GATE-TWO-NEW) …its ask the concern alone"
eq "$(cat "$STATE_DIR/tk-new.notes")" "Gate tk-gate also holds tk-child, which waits on the same answer." "(GATE-TWO-NEW) …and its note the other bead the gate holds"
has "$CALLED" "bd dep bd dep add tk-new tk-gate --type replies-to" "(GATE-TWO-NEW) …replying to the gate"
unset HAVE_CONV WAITER_ROWS

echo "# a gate two open beads wait on, engaged --from one of them, is about that one"
reset; run_engage tk-gate --from tk-subj --no-attach
eq "$RC" 0 "(GATE-FROM) a gate two open beads wait on, engaged --from one of them, exits 0"
has "$OUT" "tk-gate is a gate about tk-subj" "(GATE-FROM) …taking that bead"
has "$CALLED" "bd dep bd dep add tk-conv tk-gate --type replies-to" "(GATE-FROM) …whose conversation replies to the gate"
has "$CALLED" "session new gc-toolkit/gc-toolkit.converse-claude-opus --alias tk-conv" "(GATE-FROM) …and starting its sitting"
export HAVE_CONV=0
reset; run_engage tk-gate --from tk-child --reason "is the wording right?" --no-input --no-attach
eq "$RC" 0 "(GATE-FROM-NEW) a concern engaged on the gate --from the other bead exits 0"
has "$CALLED" "--deps tracks:tk-child" "(GATE-FROM-NEW) …filing its conversation on that bead"
hasnt "$CALLED" "--deps tracks:tk-subj" "(GATE-FROM-NEW) …and not on the first bead waiting"
has "$CALLED" "bd dep bd dep add tk-new tk-gate --type replies-to" "(GATE-FROM-NEW) …replying to the gate"
unset HAVE_CONV
# A --from bead that does not wait on the gate itself is checked against what
# holds it, which a gctk stand-in answers here from $FROM_HOLDS.
printf '#!/bin/sh\nprintf %%s "{\\"reasons\\":${FROM_HOLDS:-[]}}"\n' > "$TMP/bin/gctk-from"
chmod +x "$TMP/bin/gctk-from"
export GCTK_BIN="$TMP/bin/gctk-from"
reset; run_engage tk-gate --from tk-other --no-attach
eq "$RC" 4 "(GATE-FROM-NOT-WAITING) --from a bead the gate does not hold exits 4"
has "$OUT" "tk-other does not wait on gate tk-gate now (the beads waiting on it are tk-subj tk-child)" "(GATE-FROM-NOT-WAITING) …saying so"
hasnt "$CALLED" "session new" "(GATE-FROM-NOT-WAITING) …and starting nothing"
export GATE_WAITERS='[{"id":"tk-subj","status":"open","dependency_type":"blocks"}]'
reset; FROM_HOLDS='[{"held":"gate","id":"tk-gate","title":"Approve the rollout"}]' run_engage tk-gate --from tk-pr --no-attach
eq "$RC" 0 "(GATE-FROM-THROUGH) a gate held on the --from bead through the one bead waiting on it exits 0"
has "$OUT" "tk-gate is a gate about tk-subj" "(GATE-FROM-THROUGH) …taking that bead, as without --from"
reset; run_engage tk-gate --from tk-child --no-attach
eq "$RC" 4 "(GATE-FROM-GONE) a gate the --from bead has stopped waiting on exits 4, though another bead waits on it"
has "$OUT" "tk-child does not wait on gate tk-gate now (the beads waiting on it are tk-subj)" "(GATE-FROM-GONE) …saying so"
hasnt "$CALLED" "session new" "(GATE-FROM-GONE) …and starting nothing"
unset GCTK_BIN
export GATE_WAITERS='[{"id":"tk-subj","status":"open"},{"id":"tk-child","status":"in_progress"}]'
set +e; OUT="$(sh "$SCRIPT" engage --from tk-subj --no-input </dev/null 2>&1)"; RC=$?; set -e
eq "$RC" 2 "(GATE-FROM-ALONE) --from with no gate exits 2"
has "$OUT" "--from names the bead a gate was reached from, so it needs the gate" "(GATE-FROM-ALONE) …saying it needs the gate"
set +e; OUT="$(sh "$SCRIPT" engage --new-subject --rig gc-toolkit "a topic" --from tk-subj --no-input </dev/null 2>&1)"; RC=$?; set -e
eq "$RC" 2 "(GATE-FROM-NEW-SUBJECT) --from beside --new-subject exits 2"
export GATE_WAITERS='[{"id":"tk-subj","status":"closed"},{"id":"tk-child","status":"closed"}]'
reset; run_engage tk-gate --no-attach
eq "$RC" 4 "(GATE-NONE) a gate nothing waits on exits 4"
has "$OUT" "nothing waits on gate tk-gate" "(GATE-NONE) …saying nothing waits on it"
has "$OUT" "tk-subj tk-child" "(GATE-NONE) …naming the closed beads it was about"
hasnt "$CALLED" "session new" "(GATE-NONE) …and starting nothing"
unset GATE_WAITERS

echo "# a live sitting replying to a gate the bead waits on is warned about, never refused"
# The shared-gate variant: the anchor's sitting replies to the bring-current gate
# its rework child also waits on. Engaging the child files the child's own
# conversation, which tracks the child alone, and warns of the anchor's sitting.
export HAVE_CONV=0 CONV_SUBJECT=tk-child LIVE_SITTINGS="gc-50=gc-toolkit/gc-toolkit.tk-conv"
export BEAD_GATES='[{"id":"tk-gate","issue_type":"gate","await_type":"human","await_id":"bring-current","status":"open","title":"Rule on the merge-in","dependency_type":"blocks"}]'
export GATE_REPLIES='[{"id":"tk-conv","issue_type":"task","status":"in_progress","assignee":"gc-toolkit/gc-toolkit.tk-conv","dependency_type":"replies-to"}]'
reset; held tk-conv gc-toolkit/gc-toolkit.tk-conv
run_engage tk-child --no-attach
eq "$RC" 0 "(WARN-GATE) engaging the child beside the anchor's sitting exits 0"
has "$CALLED" "--deps tracks:tk-child" "(WARN-GATE) …filing the child's own conversation, which tracks the child alone"
has "$OUT" "tk-conv (replies to gate tk-gate)" "(WARN-GATE) …warning that a live sitting replies to a gate the child waits on"
has "$CALLED" "session new gc-toolkit/gc-toolkit.converse-claude-opus --alias tk-new" "(WARN-GATE) …and still starting the child's sitting"
unset HAVE_CONV CONV_SUBJECT LIVE_SITTINGS BEAD_GATES GATE_REPLIES

echo "# a spawn that yields no identity aborts without binding"
reset; SPAWN_EMPTY=1 run_engage tk-conv --no-attach
eq "$RC" 4 "(NOSPAWN) a session with no identity exits 4"
eq "$(asg tk-conv)" "human" "(NOSPAWN) …and the conversation stays in the queue"

echo "# a conversation another writer takes in the spawn window is not overwritten"
reset; RACE_LOST=1 RACE_WINNER="gc-toolkit/gc-toolkit.tk-conv-x" run_engage tk-conv --model codex-sol --no-attach
eq "$RC" 4 "(TAKEN) a bind lost to another writer exits 4"
has "$CALLED" "session new" "(TAKEN) …the sitting did spawn: the conversation changed after engage read it"
has "$CALLED" "bd update tk-conv --if-assignee human" "(TAKEN) …the bind is conditional, so the store rejects it (exit 13)"
eq "$(asg tk-conv)" "gc-toolkit/gc-toolkit.tk-conv-x" "(TAKEN) …the holder stays, never this engage's sitting"
has "$CALLED" "session close gc-77" "(TAKEN) …the sitting that holds nothing is closed"
has "$OUT" "not overwriting" "(TAKEN) …and the operator is told the holder was not overwritten"

echo "# a failed bind (not the race): the sitting spawned but nothing holds the conversation"
reset; BIND_FAIL=1 run_engage tk-conv --model codex-sol --no-attach
eq "$RC" 4 "(BIND-FAIL) a failed bind exits 4"
has "$CALLED" "session close gc-77" "(BIND-FAIL) …the spawned sitting is closed, not left orphaned"
eq "$(asg tk-conv)" "human" "(BIND-FAIL) …the conversation stays in the queue"

echo "# a conversation a dismiss closes while the sitting spawns is not bound, and the sitting is closed"
# bd's close keeps the assignee, so the holder engage read still holds a
# dismissed conversation: only the bind's status guard, or the read when no bind
# runs, tells a closed conversation, which no claim adopts.
reset; DISMISS_ON_SPAWN=tk-conv run_engage tk-conv --model codex-sol --no-attach
eq "$RC" 4 "(DISMISSED-QUEUE) a queued conversation dismissed during the spawn exits 4"
has "$CALLED" "bd update tk-conv --if-assignee human --if-status open" "(DISMISSED-QUEUE) …the bind is guarded on the status engage read, so the store rejects it (exit 13)"
has "$OUT" "was closed while this sitting spawned" "(DISMISSED-QUEUE) …saying the conversation closed"
has "$CALLED" "session close gc-77" "(DISMISSED-QUEUE) …closing the sitting it spawned"
eq "$(asg tk-conv)/$(cat "$STATE_DIR/tk-conv.status")" "human/closed" "(DISMISSED-QUEUE) …and the conversation stays closed with the holder the dismiss left"
hasnt "$OUT" "✓ converse-codex-sol" "(DISMISSED-QUEUE) …never reporting a sitting"
export HAVE_CONV=0
reset; DISMISS_ON_SPAWN=tk-new run_engage tk-subj --no-attach
eq "$RC" 4 "(DISMISSED-NEW) a conversation engage filed, dismissed during the spawn, exits 4"
has "$CALLED" "bd update tk-new --if-assignee human --if-status open" "(DISMISSED-NEW) …its bind guarded on the queue and open, as open filed it"
has "$CALLED" "session close gc-77" "(DISMISSED-NEW) …and the sitting it spawned is closed"
unset HAVE_CONV
reset; held tk-conv gc-toolkit/gc-toolkit.tk-conv
DISMISS_ON_SPAWN=tk-conv run_engage tk-subj --model codex-sol --no-attach
eq "$RC" 4 "(DISMISSED-LEFT) a conversation resumed under its own alias, dismissed during the spawn, exits 4"
hasnt "$CALLED" "bd update" "(DISMISSED-LEFT) …binding nothing, since it is already assigned to the alias"
has "$OUT" "reads closed" "(DISMISSED-LEFT) …its read finding it closed"
has "$CALLED" "session close gc-77" "(DISMISSED-LEFT) …and closing the sitting it spawned"
reset; held tk-conv gc-toolkit/gc-toolkit.c-tk-conv
run_engage tk-subj --no-attach
eq "$RC" 0 "(LEFT-REBIND) a conversation left under its c- alias, resumed under its bare id, exits 0"
has "$CALLED" "bd update tk-conv --if-assignee gc-toolkit/gc-toolkit.c-tk-conv --if-status in_progress --unset-metadata gc.session_id --unset-metadata gc.session_name --assignee gc-toolkit/gc-toolkit.tk-conv" "(LEFT-REBIND) …binding it guarded on the alias and the status its sitting left"
reset; held tk-conv gc-toolkit/gc-toolkit.c-tk-conv
DISMISS_ON_SPAWN=tk-conv run_engage tk-subj --no-attach
eq "$RC" 4 "(DISMISSED-LEFT-REBIND) that conversation dismissed during the spawn exits 4"
has "$OUT" "was closed while this sitting spawned" "(DISMISSED-LEFT-REBIND) …the status guard missing on the closed conversation"
eq "$(asg tk-conv)/$(cat "$STATE_DIR/tk-conv.status")" "gc-toolkit/gc-toolkit.c-tk-conv/closed" "(DISMISSED-LEFT-REBIND) …which keeps the holder the dismiss left"
has "$CALLED" "session close gc-77" "(DISMISSED-LEFT-REBIND) …and the sitting it spawned is closed"

echo "# a spawn whose answer names no alias reads it from the session list"
reset; SPAWN_NO_ALIAS=1 run_engage tk-conv --no-attach
eq "$RC" 0 "(NOALIAS-JSON) a spawn with no alias in its answer still binds"
eq "$(asg tk-conv)" "gc-toolkit/gc-toolkit.tk-conv" "(NOALIAS-JSON) …to the alias the session list reports"

echo "# an engage refused at the alias waits for the winner's bind, then takes the winner's sitting"
# Of two engages of one conversation the second is refused at `gc session new`
# having spawned nothing. Its alias holder is the engage that won, about to bind
# the conversation. The refused engage waits for that bind; the bind lands on the
# second read, so an engage that read the conversation once would name the
# winner as left over and tell the operator to close it. Bound to the alias the
# spawn was refused for, the conversation belongs to the sitting holding that
# alias, so the refused engage names that sitting as a live sitting's engage
# does, and attaches to it when it attaches.
export ALIAS_HELD="gc-81" ALIAS_HOLDER="gc-81" AFTER_REFUSAL_READS=2 AFTER_REFUSAL_ASSIGNEE="gc-toolkit/gc-toolkit.tk-conv" GC_HELM_ENGAGE_BIND_WAIT=5
reset; run_engage tk-conv --model codex-sol --no-attach
eq "$RC" 0 "(ALIAS-BOUND) an engage refused at the alias exits 0 once the winner's bind lands"
has "$CALLED" "session new gc-toolkit/gc-toolkit.converse-codex-sol --alias tk-conv" "(ALIAS-BOUND) …after its spawn was refused"
has "$OUT" "the live sitting gc-81 holds conversation tk-conv for tk-subj" "(ALIAS-BOUND) …naming the winner's sitting as the one that holds the conversation"
has "$OUT" "attach: gc session attach gc-81" "(ALIAS-BOUND) …and how to attach to it"
hasnt "$OUT" "gc session close" "(ALIAS-BOUND) …never telling them to close the sitting that won"
hasnt "$CALLED" "bd update" "(ALIAS-BOUND) …writing nothing to the conversation"
hasnt "$CALLED" "session close" "(ALIAS-BOUND) …closing nothing"
unset AFTER_REFUSAL_READS AFTER_REFUSAL_ASSIGNEE

echo "# a holder that binds the conversation to another alias is named, not taken"
export AFTER_REFUSAL_READS=2 AFTER_REFUSAL_ASSIGNEE="gc-toolkit/gc-toolkit.c-tk-conv"
reset; run_engage tk-conv --no-attach
eq "$RC" 4 "(ALIAS-OTHER) an engage refused at the alias whose conversation another alias takes exits 4"
has "$OUT" "held by 'gc-toolkit/gc-toolkit.c-tk-conv', bound while this engage was spawning" "(ALIAS-OTHER) …naming the holder"
has "$OUT" "gc-helm engage tk-conv" "(ALIAS-OTHER) …and pointing the operator at engaging it, which attaches"
hasnt "$OUT" "gc session close" "(ALIAS-OTHER) …never telling them to close a sitting"
unset AFTER_REFUSAL_READS AFTER_REFUSAL_ASSIGNEE

echo "# a holder that never binds is named as left over, and closing it is suggested only then"
export ALIAS_DECOYS=1 GC_HELM_ENGAGE_BIND_WAIT=5
reset; run_engage tk-conv --no-attach
eq "$RC" 4 "(ALIAS-LEFTOVER) a holder that never binds exits 4"
has "$OUT" "did not bind it within 5s" "(ALIAS-LEFTOVER) …after waiting for a bind that never came"
has "$OUT" "gc session close gc-81" "(ALIAS-LEFTOVER) …naming the holder to close"
has "$OUT" "If no other engage of tk-conv is still running" "(ALIAS-LEFTOVER) …only on the condition that no engage is still binding it"
hasnt "$OUT" "gc-90" "(ALIAS-LEFTOVER) …never another conversation's sitting whose alias shares the prefix"
hasnt "$OUT" "gc-91" "(ALIAS-LEFTOVER) …nor a closed sitting that once held the alias"
hasnt "$CALLED" "session close" "(ALIAS-LEFTOVER) …and it closes nothing itself"
unset ALIAS_HOLDER

echo "# an alias holder gone by the end of the wait: re-run"
reset; run_engage tk-conv --no-attach
eq "$RC" 4 "(ALIAS-GONE) an alias no open session holds any more exits 4"
has "$OUT" "no open session holds it now" "(ALIAS-GONE) …saying the holder is gone"
has "$OUT" "re-run" "(ALIAS-GONE) …and that a re-run will spawn"
hasnt "$OUT" "gc session close" "(ALIAS-GONE) …with nothing to close"
unset ALIAS_DECOYS

echo "# a conversation closed during the wait is reported, not attached to"
export AFTER_REFUSAL_READS=1 AFTER_REFUSAL_STATUS=closed
reset; run_engage tk-conv --no-attach
eq "$RC" 4 "(ALIAS-CLOSED) a conversation closed while the engage waited exits 4"
has "$OUT" "closed while this engage was spawning" "(ALIAS-CLOSED) …saying so"
hasnt "$OUT" "gc session close" "(ALIAS-CLOSED) …and naming nothing to close"
unset AFTER_REFUSAL_READS AFTER_REFUSAL_STATUS

echo "# a conversation unreadable through the wait is no proof the holder is left over"
export ALIAS_HOLDER="gc-81" AFTER_REFUSAL_UNREADABLE=1
reset; run_engage tk-conv --no-attach
eq "$RC" 4 "(ALIAS-UNREAD) an unreadable conversation exits 4"
has "$OUT" "could not be read" "(ALIAS-UNREAD) …saying it could not be read"
hasnt "$OUT" "gc session close" "(ALIAS-UNREAD) …and never telling the operator to close the holder"
unset ALIAS_HELD ALIAS_HOLDER AFTER_REFUSAL_UNREADABLE GC_HELM_ENGAGE_BIND_WAIT

echo "# two concurrent engages of one conversation: the alias admits one, and the other spawns nothing"
# A real race, not a scripted one. Both engages start together, and the stub's
# spawn holds each at a barrier until both have arrived, so both have read the
# conversation in the queue and passed every pre-spawn guard before either
# reserves anything. The stub then reserves the alias under one lock, as gascity
# does, and runs every bind as bd's compare-and-swap under one lock.
REG="$TMP/alias-registry"; rm -rf "$REG"; mkdir -p "$REG"
reset
set +e
for r in a b; do
  ( ALIAS_REGISTRY="$REG" SPAWN_BARRIER=2 \
      sh "$SCRIPT" engage tk-conv --no-attach --no-input </dev/null >"$TMP/race-$r.out" 2>&1
    echo "$?" > "$TMP/race-$r.rc" ) &
done
wait
set -e
RC_A="$(cat "$TMP/race-a.rc")"; RC_B="$(cat "$TMP/race-b.rc")"
CALLED="$(cat "$CALLS")"
eq "$(cat "$REG/arrivals-at-reserve" 2>/dev/null)" "2" "(RACE-CONCURRENT) both engages had passed the pre-spawn guards when the first reserved the alias"
eq "$(grep -c '^session new ' "$CALLS" || true)" "2" "(RACE-CONCURRENT) both engages attempted the spawn"
eq "$(grep -c '^spawned ' "$CALLS" || true)" "1" "(RACE-CONCURRENT) exactly one sitting was spawned"
[ "$RC_A" = 0 ] && [ "$RC_B" = 0 ] && ok "(RACE-CONCURRENT) both engages exit 0: one spawned the sitting, and the other found the conversation bound to it" \
  || bad "(RACE-CONCURRENT) expected both engages to exit 0 (got a=$RC_A b=$RC_B)"
LOSER=""
if grep -q 'holds conversation tk-conv' "$TMP/race-a.out"; then LOSER=a; elif grep -q 'holds conversation tk-conv' "$TMP/race-b.out"; then LOSER=b; fi
eq "$(asg tk-conv)" "gc-toolkit/gc-toolkit.tk-conv" "(RACE-CONCURRENT) the conversation is bound once, to the sitting that was spawned"
eq "$(grep -c 'bd update tk-conv --if-assignee' "$CALLS" || true)" "1" "(RACE-CONCURRENT) only the winner writes the conversation; the refused engage never reaches the bind"
LOSER_OUT="$(cat "$TMP/race-${LOSER:-b}.out")"
[ -n "$LOSER" ] && ok "(RACE-CONCURRENT) the refused engage names the winner's sitting as the one that holds the conversation" \
  || bad "(RACE-CONCURRENT) neither engage named the winner's sitting (a: $(cat "$TMP/race-a.out") b: $(cat "$TMP/race-b.out"))"
hasnt "$LOSER_OUT" "gc session close" "(RACE-CONCURRENT) …and never tells them to close it"
hasnt "$CALLED" "session close" "(RACE-CONCURRENT) no sitting is closed, because none was spawned that holds nothing"

echo "# two conversations in the queue: engage takes the oldest"
export HAVE_CONV=2
reset; run_engage tk-subj --no-attach
eq "$RC" 0 "(MULTI) a bead with two queued conversations exits 0"
has "$CALLED" "session new gc-toolkit/gc-toolkit.converse-claude-opus --alias tk-conv --no-attach" "(MULTI) …taking the oldest, the first the queue offers"
unset HAVE_CONV

echo "# a task assigned to human that tracks the bead and another is no conversation"
# A conversation tracks exactly one bead (conversation.sh), and its sign-off
# refuses any other task, so engage never binds a sitting to the two-bead task,
# though it is older than the real conversation beside it.
export HAVE_CONV=two
reset; run_engage tk-subj --no-attach
eq "$RC" 0 "(TWO-TRACKS) a bead with a two-bead task beside its queued conversation exits 0"
has "$CALLED" "session new gc-toolkit/gc-toolkit.converse-claude-opus --alias tk-conv --no-attach" "(TWO-TRACKS) …taking the real conversation"
hasnt "$CALLED" "tk-two" "(TWO-TRACKS) …and neither spawning for nor binding the two-bead task"
unset HAVE_CONV

echo "# a candidate whose own row does not read is not guessed a conversation"
reset; LIST_DROPS=tk-conv run_engage tk-subj --no-attach
eq "$RC" 4 "(UNREAD) a conversation candidate whose own row does not read exits 4"
hasnt "$CALLED" "session new" "(UNREAD) …spawning nothing"
hasnt "$CALLED" "bd update" "(UNREAD) …and binding nothing"
has "$OUT" "could not read the conversations on tk-subj" "(UNREAD) …naming the read"

echo "# a spawn failure carries gc's reason"
reset; SPAWN_EMPTY=1 run_engage tk-conv --no-attach
eq "$RC" 4 "(SPAWN-WHY) a spawn that yields no identity exits 4"
has "$OUT" "gc said: gc session new: agent" "(SPAWN-WHY) …quoting gc's stderr"
hasnt "$OUT" "rig-scoped" "(SPAWN-WHY) …with no hint that the templates are rig-scoped, since they serve the city too"
hasnt "$CALLED" "--alias c-" "(SPAWN-WHY) …a non-alias spawn failure is not retried under a c- prefix"

echo "# a conversation id the runtime refuses as an alias is retried once under c-"
# gascity session ids match ^gc-[0-9]+$, and ValidateAlias refuses any alias that
# does, so a conversation on the gascity rig with an all-numeric id cannot be the
# bare --alias. engage retries under a c- prefix no ValidateAlias rule can match.
reset; ALIAS_COLLIDE=1 run_engage tk-conv --no-attach
eq "$RC" 0 "(ALIAS-RETRY) a rejected bare alias is retried and engage exits 0"
has "$CALLED" "session new gc-toolkit/gc-toolkit.converse-claude-opus --alias tk-conv --no-attach --json" "(ALIAS-RETRY) …the bare conversation id is tried first"
has "$CALLED" "session new gc-toolkit/gc-toolkit.converse-claude-opus --alias c-tk-conv --no-attach --json" "(ALIAS-RETRY) …then retried under a c- prefix"
eq "$(asg tk-conv)" "gc-toolkit/gc-toolkit.c-tk-conv" "(ALIAS-RETRY) …and the conversation binds to the retried sitting's alias"

# run_fresh / run_fresh_tty — a clean store, then run_engage / run_engage_tty.
run_fresh()     { reset; run_engage "$@"; }
run_fresh_tty() { reset; run_engage_tty "$@"; }

echo "# a bead whose prefix names no rig is refused before anything runs"
run_fresh zz-subj --no-attach
eq "$RC" 4 "(NORIG) an unknown prefix exits 4"
has "$OUT" "matches no rig" "(NORIG) …saying so"
hasnt "$CALLED" "session new" "(NORIG) …and spawns nothing"

echo "# a subject whose rig carries no converse is refused with no side effect"
# engage refuses BEFORE it files a conversation
# or exports GC_RIG, rather than half-acting and failing at the spawn. Capability is
# read from the roster (gc agent list), not the checkout — $NO_CONVERSE makes the
# roster show gc-toolkit without converse (a proactive-only entry remains, to
# prove the guard is converse-specific).
export NO_CONVERSE=1
run_fresh tk-conv --no-attach
eq "$RC" 4 "(NOCONVERSE) a rig with no converse exits 4"
has "$OUT" "carries no converse template" "(NOCONVERSE) …saying why"
hasnt "$CALLED" "session new" "(NOCONVERSE) …spawning nothing"
hasnt "$CALLED" "bd create" "(NOCONVERSE) …filing no conversation"
hasnt "$CALLED" "bd update" "(NOCONVERSE) …binding nothing"
unset NO_CONVERSE

echo "# a city-store subject is held by the templates' city instance, spawned from the city root"
# $CITY_STORE makes every bead the stub answers a city-store bead: the city's
# own row carries the tk prefix. Gas City gives each converse template an
# instance in the city, with an empty dir in the roster and a qualified name of
# the binding and the name. engage spawns that instance by the qualified name,
# in the city root, so the sitting's claim reads the city store, and binds the
# conversation to the alias gc stores for it.
export CITY_STORE=1
run_fresh tk-subj --no-attach
eq "$RC" 0 "(CITY-BEAD) a city-store bead with a queued conversation exits 0"
has "$CALLED" "session new gc-toolkit.converse-claude-opus --alias tk-conv --no-attach --json" "(CITY-BEAD) …spawning the city instance by its qualified name"
has "$CALLED" "GC_DIR=$TMP/city" "(CITY-BEAD) …under the city root"
has "$CALLED" "PWD=$TMP/city" "(CITY-BEAD) …run in the city root"
eq "$(asg tk-conv)" "gc-toolkit.tk-conv" "(CITY-BEAD) …and binding the conversation to the city sitting's alias"
reset
set +e
OUT="$(cd "$TMP/rig" && sh "$SCRIPT" engage tk-subj --no-attach </dev/null 2>"$TMP/err")"; RC=$?
set -e
CALLED="$(cat "$CALLS")"
eq "$RC" 0 "(CITY-FROM-RIG) engaging a city-store bead from a rig's checkout exits 0"
has "$CALLED" "session new gc-toolkit.converse-claude-opus --alias tk-conv" "(CITY-FROM-RIG) …spawning the city instance"
has "$CALLED" "PWD=$TMP/city" "(CITY-FROM-RIG) …run in the city root, where no rig makes that name the rig's instance"
hasnt "$CALLED" "PWD=$TMP/rig" "(CITY-FROM-RIG) …and not in the checkout engage was run from"
reset
set +e
OUT="$(cd "$TMP/rig" && HAVE_CONV=0 sh "$SCRIPT" engage tk-subj --reason "a city question" --no-input --no-attach </dev/null 2>"$TMP/err")"; RC=$?
set -e
CALLED="$(cat "$CALLS")"
eq "$RC" 0 "(CITY-FROM-RIG-NEW) engaging a city-store bead with no conversation from a rig's checkout exits 0"
eq "$(cat "$STATE_DIR/tk-new.cwd" 2>/dev/null)" "$TMP/city" "(CITY-FROM-RIG-NEW) …filing its conversation from the city root, so it lands in the city store"
has "$CALLED" "session new gc-toolkit.converse-claude-opus --alias tk-new" "(CITY-FROM-RIG-NEW) …and the city instance holds it"
run_fresh tk-conv --no-attach
eq "$RC" 0 "(CITY-CONV) engaging a queued city-store conversation exits 0"
has "$CALLED" "session new gc-toolkit.converse-claude-opus --alias tk-conv" "(CITY-CONV) …spawning the city instance for it"
eq "$(asg tk-conv)" "gc-toolkit.tk-conv" "(CITY-CONV) …and binding it to that sitting"
GATE_WAITERS='[{"id":"tk-subj","status":"open","dependency_type":"blocks"}]' run_fresh tk-gate --no-attach
eq "$RC" 0 "(CITY-GATE) engaging a city-store gate exits 0"
has "$OUT" "tk-gate is a gate about tk-subj" "(CITY-GATE) …taking the bead waiting on it"
has "$CALLED" "bd dep bd dep add tk-conv tk-gate --type replies-to" "(CITY-GATE) …whose conversation replies to the gate"
has "$CALLED" "session new gc-toolkit.converse-claude-opus --alias tk-conv" "(CITY-GATE) …in the city instance"
run_fresh tk-subj --model codex-sol --no-attach
has "$CALLED" "session new gc-toolkit.converse-codex-sol --alias tk-conv" "(CITY-MODEL) --model picks that template's city instance"
ROSTER_BROKEN=1 run_fresh tk-subj --no-attach
eq "$RC" 0 "(CITY-ROSTER-UNREAD) a roster gc does not answer refuses nothing"
has "$CALLED" "session new converse-claude-opus --alias tk-conv" "(CITY-ROSTER-UNREAD) …and the spawn takes the bare name, which resolves from the city root"
has "$CALLED" "PWD=$TMP/city" "(CITY-ROSTER-UNREAD) …where it runs"
NO_CITY_CONVERSE=1 run_fresh tk-subj --no-attach
eq "$RC" 4 "(CITY-NOINSTANCE) a roster with no city instance refuses a city-store bead, exit 4"
has "$OUT" "its rig 'mycity' ($TMP/city) carries no converse template" "(CITY-NOINSTANCE) …saying why"
hasnt "$CALLED" "session new" "(CITY-NOINSTANCE) …spawning nothing"
hasnt "$CALLED" "bd create" "(CITY-NOINSTANCE) …filing no conversation"
hasnt "$CALLED" "bd update" "(CITY-NOINSTANCE) …binding nothing"
run_fresh "tidy the city config" --new-subject --rig mycity --no-input --no-attach
eq "$RC" 0 "(NEWSUBJ-CITY) --new-subject --rig <the city> exits 0"
eq "$(cat "$STATE_DIR/newsubj.store")" "--city=$TMP/city" "(NEWSUBJ-CITY) …filing the subject in the city store"
has "$CALLED" "--deps tracks:tk-newsubj" "(NEWSUBJ-CITY) …then its conversation, which tracks it"
has "$CALLED" "session new gc-toolkit.converse-claude-opus --alias tk-new" "(NEWSUBJ-CITY) …held by the city instance"
unset CITY_STORE

echo "# an importer whose CHECKOUT holds no converse template is still engageable (roster-sourced)"
# The regression: capability must come from the import-resolved roster,
# not a glob of the rig's checkout. Only the pack-source rig keeps agents/converse-*
# in its tree; every importer obtains converse through the roster. $TMP/rig-bare is
# a checkout with no converse templates, yet the default roster registers converse
# for gc-toolkit — so engage clears the converse guard and spawns, where the old
# glob predicate would have refused.
export RIG_PATH="$TMP/rig-bare"
run_fresh tk-conv --no-attach
eq "$RC" 0 "(IMPORTER) an importer with converse in the roster but not the checkout engages"
has "$CALLED" "session new gc-toolkit/gc-toolkit.converse-claude-opus --alias tk-conv" "(IMPORTER) …spawning the converse sitting"
export RIG_PATH="$TMP/rig"

echo "# attach behaviour: default attaches, --no-attach does not"
run_fresh tk-conv --no-attach
hasnt "$CALLED" "session attach" "(ATTACH) --no-attach does not attach"
run_fresh tk-conv
has "$CALLED" "session attach gc-77" "(ATTACH) the default attaches to the captured session id"
hasnt "$CALLED" "session nudge" "(ATTACH) …and a claude-opus sitting is not kicked; it self-starts before the operator lands"
run_fresh tk-conv --model codex-sol
has "$CALLED" "session attach gc-77" "(ATTACH) a codex sitting is attached the same way"
hasnt "$CALLED" "session nudge" "(ATTACH) …and is not kicked either; it self-starts before the operator lands"

echo "# the attach waits for the reconciler to start the sitting"
# `gc session attach` on a sitting the reconciler has not launched yet launches it
# itself, with no prompt, and the sitting idles until someone types into it. So
# the attach path polls the sitting's state in `gc session list` and attaches
# only once it reads active, never while it is start-pending or creating.
run_fresh tk-conv
eq "$(cat "$POLLS")" 1 "(START-ACTIVE) a sitting already started is read once"
hasnt "$OUT" "waiting for the reconciler" "(START-ACTIVE) …and attached with no wait announced"

START_STATES="start-pending creating active" run_fresh tk-conv
eq "$RC" 0 "(START-WAIT) an engage whose sitting starts on the third listing exits 0"
eq "$(cat "$POLLS")" 3 "(START-WAIT) …reading the sitting until it reads active"
last_poll=$(printf '%s\n' "$CALLED" | grep -n '^session list' | tail -1 | cut -d: -f1 || true)
attach_line=$(printf '%s\n' "$CALLED" | grep -n '^session attach' | head -1 | cut -d: -f1 || true)
if [ -n "$last_poll" ] && [ -n "$attach_line" ] && [ "$last_poll" -lt "$attach_line" ]; then
  ok "(START-WAIT) …and attaching only after the listing that reads it active"
else
  bad "(START-WAIT) expected the last listing (line ${last_poll:-none}) before the attach (line ${attach_line:-none})"
fi
has "$OUT" "waiting for the reconciler to start s-gc-77 (it is start-pending), then attaching; Ctrl-C stops the wait and leaves it starting" \
    "(START-WAIT) …telling the operator what it waits on, and that Ctrl-C leaves it starting"

# A start on a busy controller can take minutes, so nothing short of the
# backstop ends the wait. On the fake clock the listings are ten seconds apart,
# so the fifteenth reads the sitting 140s after the wait opened.
FAKE_CLOCK="$TMP/clock" FAKE_CLOCK_SCALE=10 START_STATES="$(reps start-pending 14) active" run_fresh tk-conv
eq "$RC" 0 "(START-LONG) a sitting still start-pending after two minutes is waited on"
eq "$(cat "$POLLS")" 15 "(START-LONG) …read until it reads active, 140s in"
has "$CALLED" "session attach gc-77" "(START-LONG) …and attached then"
hasnt "$OUT" "has not started" "(START-LONG) …with no give-up"
has "$OUT" "still waiting after 2m00s: s-gc-77 is start-pending" \
    "(START-LONG) …reporting the time waited as it passes two minutes"

# The wait reports itself: a line when it opens, one when the state changes,
# and one every 30s. A listing that did not read is no change of state, and
# neither is the same state read again after it.
FAKE_CLOCK="$TMP/clock" FAKE_CLOCK_SCALE=10 START_STATES="start-pending start-pending creating broken creating active" run_fresh tk-conv
eq "$RC" 0 "(START-PROGRESS) an engage whose sitting goes start-pending, creating, active exits 0"
has "$OUT" "waiting for the reconciler to start s-gc-77 (it is start-pending)" \
    "(START-PROGRESS) the wait opens with the state it read"
has "$OUT" "s-gc-77 is now creating, after 20s" "(START-PROGRESS) …prints a line when the state changes"
eq "$(printf '%s\n' "$OUT" | grep -c 'is now' || true)" 1 \
    "(START-PROGRESS) …and only then: neither a listing that did not read nor the same state read again prints one"
has "$OUT" "still waiting after 30s: s-gc-77 could not be read from 'gc session list'" \
    "(START-PROGRESS) …and a line every 30s with the time waited and what the last listing read"
has "$CALLED" "session attach gc-77" "(START-PROGRESS) …then attaches"

GC_HELM_ENGAGE_WAIT_TIMEOUT=2 START_STATES="start-pending" run_fresh tk-conv
eq "$RC" 4 "(START-TIMEOUT) a sitting still unstarted at the GC_HELM_ENGAGE_WAIT_TIMEOUT bound exits 4: the engage put no sitting in front of the operator"
hasnt "$CALLED" "session attach" "(START-TIMEOUT) …and is NOT attached, since the attach would launch it without its prompt"
polls=$(cat "$POLLS")
if [ "${polls:-0}" -ge 2 ]; then
  ok "(START-TIMEOUT) …after reading it more than once"
else
  bad "(START-TIMEOUT) expected at least 2 listings before giving up (got ${polls:-0})"
fi
has "$OUT" "the reconciler has not started s-gc-77 after 2s" "(START-TIMEOUT) …saying the reconciler has not started it"
has "$OUT" "start-pending" "(START-TIMEOUT) …naming the state it last read"
has "$OUT" "Attach once it reads active there: gc session attach gc-77" "(START-TIMEOUT) …and giving the attach to run once it is up"
eq "$(asg tk-conv)" "gc-toolkit/gc-toolkit.tk-conv" "(START-TIMEOUT) …leaving the conversation bound to the sitting"

# The bound is a backstop set above the controller's own limits: 15 minutes
# unless GC_HELM_ENGAGE_WAIT_TIMEOUT says otherwise. On the fake clock the
# listings are a minute apart, at minutes 0 through 15.
FAKE_CLOCK="$TMP/clock" FAKE_CLOCK_SCALE=60 START_STATES="start-pending" run_fresh tk-conv
eq "$RC" 4 "(START-BACKSTOP) a sitting that never leaves start-pending exits 4 at the default bound"
eq "$(cat "$POLLS")" 16 "(START-BACKSTOP) …which is 15 minutes"
has "$OUT" "the reconciler has not started s-gc-77 after 15m00s" "(START-BACKSTOP) …naming the wait in minutes"
hasnt "$CALLED" "session attach" "(START-BACKSTOP) …without attaching"

FAKE_CLOCK="$TMP/clock" FAKE_CLOCK_SCALE=10 START_STATES="$(reps start-pending 14) gone" run_fresh tk-conv
eq "$RC" 4 "(START-ENDED-LATE) a sitting that ends after a wait of minutes exits 4"
eq "$(cat "$POLLS")" 15 "(START-ENDED-LATE) …at the first listing it is gone from"
has "$OUT" "ended before the reconciler started it (its state in 'gc session list': gone)" "(START-ENDED-LATE) …saying the sitting ended"
hasnt "$CALLED" "session attach" "(START-ENDED-LATE) …without attaching"

GC_HELM_ENGAGE_WAIT_TIMEOUT=60 START_STATES="start-pending gone" run_fresh tk-conv
eq "$RC" 4 "(START-CLOSED) a sitting listed and then gone from the list (closed, read from the store) exits 4"
hasnt "$CALLED" "session attach" "(START-CLOSED) …without attaching"
eq "$(cat "$POLLS")" 2 "(START-CLOSED) …at the first listing it is gone from, not at the bound"
has "$OUT" "ended before the reconciler started it (its state in 'gc session list': gone)" "(START-CLOSED) …saying the sitting ended"
has "$OUT" "so there is nothing to attach. Re-run to start a new sitting on conversation tk-conv: gc-helm attach tk-conv" \
    "(START-CLOSED) …and naming the attach of the conversation, which starts a new sitting on it"
hasnt "$OUT" "gc bd update" "(START-CLOSED) …printing no store write to run by hand"
eq "$(grep -c '^bd update' "$CALLS" || true)" "1" "(START-CLOSED) …writing nothing to the conversation after its bind"
eq "$(asg tk-conv)" "gc-toolkit/gc-toolkit.tk-conv" "(START-CLOSED) …so it stays bound to the sitting's alias"

GC_HELM_ENGAGE_WAIT_TIMEOUT=60 START_STATES="closed" run_fresh tk-conv
eq "$RC" 4 "(START-CLOSED-ROW) a sitting listed closed, as gc lists a closed session, exits 4"
hasnt "$CALLED" "session attach" "(START-CLOSED-ROW) …without attaching"
eq "$(cat "$POLLS")" 1 "(START-CLOSED-ROW) …at the first listing"
has "$OUT" "state in 'gc session list': closed" "(START-CLOSED-ROW) …naming it closed"

# An open sitting listed with no state is a create still under way, as Gas
# City's own wait for a new session reads it, so it is waited on like one
# start-pending.
FAKE_CLOCK="$TMP/clock" START_STATES="blank blank active" run_fresh tk-conv
eq "$RC" 0 "(START-BLANK) a sitting listed with no state is waited on, not read as closed"
eq "$(cat "$POLLS")" 3 "(START-BLANK) …read until it reads active"
has "$CALLED" "session attach gc-77" "(START-BLANK) …and attached then"
has "$OUT" "waiting for the reconciler to start s-gc-77 (it is listed with no state yet)" "(START-BLANK) …saying what the listing showed"
FAKE_CLOCK="$TMP/clock" START_STATES="blank gone" run_fresh tk-conv
eq "$RC" 4 "(START-BLANK-GONE) a sitting listed with no state that then leaves the list has ended, and exits 4"
eq "$(cat "$POLLS")" 2 "(START-BLANK-GONE) …at the listing it is gone from"
hasnt "$CALLED" "session attach" "(START-BLANK-GONE) …without attaching"

GC_HELM_ENGAGE_WAIT_TIMEOUT=60 START_STATES="failed-create" run_fresh tk-conv
eq "$RC" 4 "(START-FAILED) a sitting whose create failed exits 4"
hasnt "$CALLED" "session attach" "(START-FAILED) …without attaching"
has "$OUT" "state in 'gc session list': failed-create" "(START-FAILED) …naming the state"
eq "$(asg tk-conv)" "gc-toolkit/gc-toolkit.tk-conv" "(START-FAILED) …and leaving the conversation bound to the sitting's alias"
# The attach that message names engages the conversation with --no-input, and
# this case runs that engage on what the failure left: the conversation bound to
# the alias of a sitting listed failed-create. The new sitting is a session of
# its own, which starts. The engage spawns it under that alias, takes the
# conversation with no bind, and attaches it once it starts.
: > "$CALLS"; : > "$SPAWNED"; : > "$POLLS"
printf 'gc-50 gc-toolkit/gc-toolkit.tk-conv\n' > "$STATE_DIR/live"
LIVE_STATES="failed-create" run_engage tk-conv --no-input
eq "$RC" 0 "(START-RERUN) engage --no-input, the call the named attach makes, exits 0"
has "$CALLED" "session new gc-toolkit/gc-toolkit.converse-claude-opus --alias tk-conv --no-attach" "(START-RERUN) …spawning a new sitting under the conversation's alias"
hasnt "$CALLED" "bd update" "(START-RERUN) …with no bind, since the conversation is still assigned to that alias"
has "$CALLED" "session attach gc-77" "(START-RERUN) …and attaching the new sitting once it starts"
hasnt "$CALLED" "session attach gc-50" "(START-RERUN) …not the one that failed"

# A sitting not listed yet may only lag the supervisor's read cache, and a
# listing that fails says nothing about the sitting, so neither ends the wait.
GC_HELM_ENGAGE_WAIT_TIMEOUT=60 START_STATES="gone gone active" run_fresh tk-conv
eq "$RC" 0 "(START-UNLISTED) a sitting not yet listed is waited on, not read as closed"
has "$CALLED" "session attach gc-77" "(START-UNLISTED) …and attached once it reads active"
GC_HELM_ENGAGE_WAIT_TIMEOUT=60 START_STATES="broken active" run_fresh tk-conv
eq "$RC" 0 "(START-UNREADABLE) a listing that fails is waited through"
has "$CALLED" "session attach gc-77" "(START-UNREADABLE) …and the sitting attached once a listing reads it active"

echo "# an attach right after a start reaches the sitting the start spawned, listed or not"
# The conversation form starts a conversation with `engage <conversation>
# --no-input --no-attach`, which spawns the sitting and binds the conversation
# to the sitting's alias, and then attaches with `engage <conversation>
# --no-input`. That second engage can run while `gc session list`, which the
# supervisor answers from its read cache, does not list the new sitting yet, or
# lists it with no state. The conversation is bound to its own sitting's alias
# then, so that sitting holds it: the attach waits for it to start and attaches
# it, spawning no second sitting, closing nothing and writing nothing.
# $ALIAS_KEEPS has the stub refuse a spawn under the alias the first sitting
# holds, as gascity refuses an alias an open session holds.
export ALIAS_KEEPS=1 GC_HELM_ENGAGE_BIND_WAIT=3
for window in unlisted blank; do
  reset
  run_engage tk-conv --no-input --no-attach
  eq "$RC" 0 "(FORM-ATTACH-${window}) the start spawns the sitting and binds the conversation to its alias"
  : > "$CALLS"; : > "$POLLS"
  case "$window" in
    unlisted) states="gone gone gone gone start-pending active" ;;
    blank)    states="blank blank blank blank start-pending active" ;;
  esac
  FAKE_CLOCK="$TMP/clock" GC_HELM_ENGAGE_WAIT_TIMEOUT=600 START_STATES="$states" run_engage tk-conv --no-input
  eq "$RC" 0 "(FORM-ATTACH-${window}) the attach that follows exits 0"
  has "$CALLED" "session attach gc-77" "(FORM-ATTACH-${window}) …attaching the sitting the start spawned"
  attach_at=$(printf '%s\n' "$CALLED" | grep -n '^session attach' | head -1 | cut -d: -f1 || true)
  polls_before=$(printf '%s\n' "$CALLED" | head -n "${attach_at:-0}" | grep -c '^session list' || true)
  [ -n "$attach_at" ] && [ "$polls_before" -ge 6 ] \
    && ok "(FORM-ATTACH-${window}) …only once a listing reads it active" \
    || bad "(FORM-ATTACH-${window}) …only once a listing reads it active (attach at ${attach_at:-none}, listings before it ${polls_before:-0})"
  hasnt "$CALLED" "session close" "(FORM-ATTACH-${window}) …closing nothing"
  hasnt "$OUT" "gc session close" "(FORM-ATTACH-${window}) …and never telling the operator to close the sitting that holds the conversation"
  hasnt "$CALLED" "bd update" "(FORM-ATTACH-${window}) …writing nothing to the conversation"
  eq "$(asg tk-conv)" "gc-toolkit/gc-toolkit.tk-conv" "(FORM-ATTACH-${window}) …which stays bound to the sitting's alias"
done

# With --no-attach the engage names the sitting that holds the conversation and
# attaches nothing. While the list does not show the sitting it names it by its
# alias, and the attach to run is the conversation's.
reset
run_engage tk-conv --no-input --no-attach
: > "$CALLS"; : > "$POLLS"
FAKE_CLOCK="$TMP/clock" START_STATES="gone" run_engage tk-conv --no-input --no-attach
eq "$RC" 0 "(ALIAS-OWN-NOATTACH) a second --no-attach engage while the list does not show the sitting exits 0"
has "$OUT" "conversation tk-conv for tk-subj is held by its sitting gc-toolkit/gc-toolkit.tk-conv, which 'gc session list' does not show yet" \
    "(ALIAS-OWN-NOATTACH) …naming the sitting by its alias"
has "$OUT" "attach: gc-helm attach tk-conv" "(ALIAS-OWN-NOATTACH) …and the attach of the conversation to run"
hasnt "$CALLED" "session attach" "(ALIAS-OWN-NOATTACH) …attaching nothing"
hasnt "$CALLED" "session close" "(ALIAS-OWN-NOATTACH) …closing nothing"
hasnt "$CALLED" "bd update" "(ALIAS-OWN-NOATTACH) …writing nothing"

# A sitting the list never shows within the wait is not attached, since an
# attach to a sitting the reconciler has not started launches it without its
# prompt.
reset
run_engage tk-conv --no-input --no-attach
: > "$CALLS"; : > "$POLLS"
FAKE_CLOCK="$TMP/clock" GC_HELM_ENGAGE_WAIT_TIMEOUT=5 START_STATES="gone" run_engage tk-conv --no-input
eq "$RC" 4 "(ALIAS-OWN-UNLISTED) an attach whose sitting the list never shows within the wait exits 4"
hasnt "$CALLED" "session attach" "(ALIAS-OWN-UNLISTED) …attaching nothing"
has "$OUT" "the reconciler has not started gc-toolkit/gc-toolkit.tk-conv after 5s (its state in 'gc session list': unlisted)" \
    "(ALIAS-OWN-UNLISTED) …naming the sitting by its alias and what the list showed"
has "$OUT" "Attach once it reads active there: gc-helm attach tk-conv" "(ALIAS-OWN-UNLISTED) …and the attach of the conversation"
hasnt "$OUT" "gc session close" "(ALIAS-OWN-UNLISTED) …never telling them to close it"
unset ALIAS_KEEPS GC_HELM_ENGAGE_BIND_WAIT

echo "# --no-attach has no attach to gate, so it does not wait"
GC_HELM_ENGAGE_WAIT_TIMEOUT=60 START_STATES="start-pending" run_fresh tk-conv --no-attach
eq "$RC" 0 "(NOATTACH-NOWAIT) --no-attach on an unstarted sitting exits 0"
polls=$(cat "$POLLS")
eq "${polls:-0}" 0 "(NOATTACH-NOWAIT) …without reading the sitting's state"
hasnt "$OUT" "waiting for the reconciler" "(NOATTACH-NOWAIT) …or announcing a wait"

echo "# Ctrl-C during the wait stops the wait and leaves the sitting starting"
# The operator who stops waiting keeps the engage: the conversation stays
# bound, the sitting is neither closed nor attached, and engage says how to
# reach it once it is up.
reset; START_STATES="start-pending" run_engage_interrupted tk-conv
eq "$RC" 130 "(START-INTERRUPT) Ctrl-C during the wait exits 130"
has "$OUT" "stopped waiting after" "(START-INTERRUPT) …saying the wait stopped"
has "$OUT" "Conversation tk-conv stays held by s-gc-77, which the reconciler goes on starting; attach once it reads active in 'gc session list': gc session attach gc-77" \
    "(START-INTERRUPT) …and printing the attach to run once the sitting is up"
hasnt "$CALLED" "session attach" "(START-INTERRUPT) …without attaching"
hasnt "$CALLED" "session close" "(START-INTERRUPT) …or closing the sitting"
eq "$(asg tk-conv)" "gc-toolkit/gc-toolkit.tk-conv" "(START-INTERRUPT) …and the conversation still bound to it"
hasnt "$CALLED" "session nudge" "(START-INTERRUPT) …and the sitting is not kicked; it begins from its prompt once it starts"
# A terminal that goes away under the wait, and a TERM, stop it the same way.
reset; INTERRUPT_SIG=HUP START_STATES="start-pending" run_engage_interrupted tk-conv
eq "$RC" 129 "(INTERRUPT-HUP) a hang-up during the wait exits 129"
has "$OUT" "stopped waiting after" "(INTERRUPT-HUP) …through the same stop as Ctrl-C"
hasnt "$CALLED" "session close" "(INTERRUPT-HUP) …and leaving it open"
eq "$(asg tk-conv)" "gc-toolkit/gc-toolkit.tk-conv" "(INTERRUPT-HUP) …with the conversation still bound to it"
reset; INTERRUPT_SIG=TERM START_STATES="start-pending" run_engage_interrupted tk-conv
eq "$RC" 143 "(INTERRUPT-TERM) a TERM during the wait exits 143"
has "$OUT" "stopped waiting after" "(INTERRUPT-TERM) …through the same stop as Ctrl-C"

echo "# a suspended subject rig is refused before anything spawns"
# engage spawns a sitting the reconciler must sustain; on a suspended rig the
# reconciler skips its agents, so the sitting never comes up and the conversation
# would strand bound to it. Refuse before spawning, and name the resume as the fix.
export RIG_SUSPENDED=true
run_fresh tk-conv --no-attach
eq "$RC" 4 "(SUSPENDED) engaging on a suspended rig exits 4"
hasnt "$CALLED" "session new" "(SUSPENDED) …and spawns nothing"
has "$OUT" "is suspended" "(SUSPENDED) …saying the rig is suspended"
has "$OUT" "gc rig resume gc-toolkit" "(SUSPENDED) …and naming the resume as the fix"
unset RIG_SUSPENDED

echo "# a city whose controller is down is refused before anything spawns"
# The reconciler, the controller's loop, is what launches the sitting; the HQ
# row's running is gc's probe of that controller, and gc status confirms it.
export HQ_RUNNING=false STATUS_CONTROLLER=false
run_fresh tk-conv --no-attach
eq "$RC" 4 "(CTRL-DOWN) engaging while the city controller is down exits 4"
hasnt "$CALLED" "session new" "(CTRL-DOWN) …and spawns nothing"
has "$CALLED" "status --json" "(CTRL-DOWN) …having asked gc status about the HQ reading"
has "$OUT" "city controller did not answer" "(CTRL-DOWN) …saying the controller did not answer"
has "$OUT" "both report it not running" "(CTRL-DOWN) …and that both readings agree"
has "$OUT" "gc status" "(CTRL-DOWN) …and pointing at the city's status"
hasnt "$OUT" "gc rig status" "(CTRL-DOWN) …not at the subject rig's"
unset HQ_RUNNING STATUS_CONTROLLER

echo "# an HQ running=false that gc status cannot confirm or clear still refuses"
# The ping missed and the second reading has nothing to say: a gc status that
# prints nothing, prints something that is not JSON, or reports a supervisor
# that is up but cannot tell. The HQ reading stands.
export HQ_RUNNING=false
for _st in "" broken unknown; do
    STATUS_CONTROLLER="$_st" run_fresh tk-conv --no-attach
    eq "$RC" 4 "(CTRL-NOREAD:${_st:-empty}) an unconfirmed HQ running=false exits 4"
    hasnt "$CALLED" "session new" "(CTRL-NOREAD:${_st:-empty}) …and spawns nothing"
    has "$OUT" "'gc status' could not tell" "(CTRL-NOREAD:${_st:-empty}) …saying gc status could not tell"
done
unset HQ_RUNNING

echo "# an HQ running=false that gc status contradicts engages"
# A loaded controller can miss the socket ping that sets the HQ row; the
# supervisor-aware reading in gc status answering running clears it.
export HQ_RUNNING=false STATUS_CONTROLLER=true
run_fresh tk-conv --no-attach
eq "$RC" 0 "(CTRL-PING-MISSED) engaging when gc status reports the controller running exits 0"
has "$CALLED" "status --json" "(CTRL-PING-MISSED) …after asking gc status"
has "$CALLED" "session new gc-toolkit/gc-toolkit.converse-claude-opus --alias tk-conv" "(CTRL-PING-MISSED) …and spawns the sitting"
unset HQ_RUNNING STATUS_CONTROLLER

echo "# a rig list with no HQ row reads as unknown and does not refuse"
# An older gc, or one that stops listing the HQ, gives no controller reading.
# Unknown never refuses, and gc status is not asked for a reading nothing
# contradicts.
export NO_HQ_ROW=1 STATUS_CONTROLLER=false
run_fresh tk-conv --no-attach
eq "$RC" 0 "(NO-HQ) engaging with no HQ row in the rig list exits 0"
has "$CALLED" "session new gc-toolkit/gc-toolkit.converse-claude-opus --alias tk-conv" "(NO-HQ) …and spawns the sitting"
hasnt "$CALLED" "status --json" "(NO-HQ) …without asking gc status"
unset NO_HQ_ROW STATUS_CONTROLLER

echo "# a suspended rig is refused on its suspension even while the controller is down"
# The suspension is checked first, so the refusal names the fix that is the
# subject rig's own, and gc status is never asked.
export HQ_RUNNING=false RIG_SUSPENDED=true STATUS_CONTROLLER=false
run_fresh tk-conv --no-attach
eq "$RC" 4 "(SUSPENDED-CTRL-DOWN) a suspended rig with the controller down exits 4"
has "$OUT" "is suspended" "(SUSPENDED-CTRL-DOWN) …on the suspension"
hasnt "$OUT" "city controller" "(SUSPENDED-CTRL-DOWN) …not on the controller"
hasnt "$CALLED" "status --json" "(SUSPENDED-CTRL-DOWN) …and gc status is not asked"
unset HQ_RUNNING RIG_SUSPENDED STATUS_CONTROLLER

echo "# an idle subject rig (running=false) engages while the controller is up"
# A rig row's running=false is what gc reports for an idle rig, and an idle rig
# is not a down one: the reconciler launches the sitting there like anywhere else.
export HQ_RUNNING=true RIG_SUSPENDED=false RIG_RUNNING=false
run_fresh tk-conv --no-attach
eq "$RC" 0 "(IDLE) engaging on an idle rig exits 0"
has "$CALLED" "session new gc-toolkit/gc-toolkit.converse-claude-opus --alias tk-conv" "(IDLE) …and spawns the sitting"
hasnt "$CALLED" "status --json" "(IDLE) …and an HQ running=true asks gc status nothing"
unset HQ_RUNNING RIG_SUSPENDED RIG_RUNNING

echo "# a suspended rig is refused even while the controller is up"
export HQ_RUNNING=true RIG_SUSPENDED=true
run_fresh tk-conv --no-attach
eq "$RC" 4 "(SUSPENDED-CTRL-UP) a suspended rig still exits 4 with the controller up"
has "$OUT" "is suspended" "(SUSPENDED-CTRL-UP) …on the suspension"
unset HQ_RUNNING RIG_SUSPENDED

echo "# an explicitly live city (controller running, rig not suspended) spawns as normal"
# The guard refuses only on suspended=true or an HQ running=false, so a city gc
# reports as live must engage exactly as one that reports neither flag.
export HQ_RUNNING=true RIG_SUSPENDED=false RIG_RUNNING=true
run_fresh tk-conv --no-attach
eq "$RC" 0 "(LIVE) engaging on an explicitly live city exits 0"
has "$CALLED" "session new gc-toolkit/gc-toolkit.converse-claude-opus --alias tk-conv" "(LIVE) …and spawns the sitting"
unset HQ_RUNNING RIG_SUSPENDED RIG_RUNNING

# ── Interactive TTY flow + starter/model/debug ───────────────────────
echo
echo "# the model set is the configured converse-* variants; bare 'converse' is excluded"
# --model validates against the globbed variants (claude-opus, claude-fable,
# codex-astra and codex-sol from the fixture agents dir, claude-opus first);
# the bare 'converse' pool template is not an engage variant.
run_fresh tk-conv --model converse --no-attach
eq "$RC" 2 "(IA-MODEL-SET) --model converse (the bare pool template) is not a variant, exit 2"
hasnt "$CALLED" "session new" "(IA-MODEL-SET) …and nothing spawned"
has "$OUT" "must be one of: claude-opus claude-fable codex-astra codex-sol (got 'converse')" "(IA-MODEL-SET) …the message lists the variants engage offers, claude-opus first"

echo "# every success carries a ✓ summary on stdout and an always-on [debug] line"
run_fresh tk-conv --no-attach
eq "$RC" 0 "(IA-DEBUG) engaging exits 0"
has "$OUT" "[debug] conversation=tk-conv" "(IA-DEBUG) the provenance rides an always-on [debug] line"
has "$OUT" "sitting=gc-77" "(IA-DEBUG) …carrying the sitting id"
has "$OUT" "work_dir=/w" "(IA-DEBUG) …and the sitting work_dir"
has "$OUT" "✓ converse-claude-opus" "(IA-DEBUG) …and the human summary names the sitting template"

echo "# --no-input keeps the non-interactive one-shot behavior (takes the queued conversation)"
run_fresh tk-subj --no-input --no-attach
eq "$RC" 0 "(IA-NOINPUT) --no-input on a bead with a queued conversation exits 0"
hasnt "$CALLED" "bd create" "(IA-NOINPUT) …taking that conversation, filing nothing"
has "$CALLED" "session new gc-toolkit/gc-toolkit.converse-claude-opus --alias tk-conv" "(IA-NOINPUT) …with no prompts"

echo "# --template pre-fills the starter and skips its prompt (here under --no-input)"
run_fresh tk-subj --template unstick-a-stall --no-input --no-attach
eq "$RC" 0 "(IA-TEMPLATE-FLAG) --template files a new conversation with the seed, exit 0"
has "$CALLED" "bd create" "(IA-TEMPLATE-FLAG) …a new conversation is filed"
has "$CALLED" "looks stalled" "(IA-TEMPLATE-FLAG) …carrying the seed body"
hasnt "$OUT" "already open" "(IA-TEMPLATE-FLAG) …past the queue's join"

echo "# an unknown --template is refused before anything spawns"
run_fresh tk-subj --template bogus --no-input --no-attach
eq "$RC" 2 "(IA-TEMPLATE-BAD) an unknown --template exits 2"
has "$OUT" "unknown --template" "(IA-TEMPLATE-BAD) …naming the fault"
hasnt "$CALLED" "session new" "(IA-TEMPLATE-BAD) …and nothing spawned"

echo "# --reason and --template both set the opener — they conflict"
run_fresh tk-subj --reason x --template discuss-broadly --no-input --no-attach
eq "$RC" 2 "(IA-REASON-TEMPLATE) --reason and --template together exit 2"
has "$OUT" "both set the opening message" "(IA-REASON-TEMPLATE) …saying why"
hasnt "$CALLED" "bd create" "(IA-REASON-TEMPLATE) …and nothing filed"

echo "# --new-subject: file a fresh subject in a chosen rig, then engage it"
# One-shot: --rig names the rig, the positional is the subject title. The subject
# is created with gc.origin=operator in that rig's .beads store, assigned to
# human so no first reaction starts on it before its conversation exists, then
# its one conversation is filed, the subject is handed to it, and a sitting is
# spawned. From then the conversation's tracks edge keeps a first reaction off
# the subject, so no marker rides the create.
run_fresh "ship the new intake flow" --new-subject --rig gc-toolkit --no-input --no-attach
eq "$RC" 0 "(NEWSUBJ) --new-subject --rig --no-input exits 0"
has "$(cat "$STATE_DIR/newsubj.metadata")" '"gc.origin":"operator"' "(NEWSUBJ) the subject is created with gc.origin=operator (honest origin)"
eq "$(cat "$STATE_DIR/newsubj.assignee" 2>/dev/null)" "human" "(NEWSUBJ) …assigned to human in its create"
eq "$(cat "$STATE_DIR/tk-newsubj.assignee" 2>/dev/null)" "" "(NEWSUBJ) …and handed to its conversation once that is filed"
has "$(printf '%s\n' "$CALLED" | grep 'update tk-newsubj' || true)" "--if-status open --if-assignee human --assignee" "(NEWSUBJ) …in one write guarded on the state it was filed in"
eq "$(cat "$STATE_DIR/newsubj.store")" "--rig=gc-toolkit" "(NEWSUBJ) …in the chosen rig's store (cross-rig create)"
eq "$(cat "$STATE_DIR/newsubj.title")" "ship the new intake flow" "(NEWSUBJ) …titled with the question, which is short"
has "$OUT" "filed subject tk-newsubj in rig 'gc-toolkit'" "(NEWSUBJ) reports the filed subject"
has "$CALLED" "session new gc-toolkit/gc-toolkit.converse-claude-opus --alias tk-new --no-attach" "(NEWSUBJ) then engages the one conversation it filed"
# The question is the conversation's opener when no --reason/--template is
# given: the conversation cmd_open files carries it as its ask.
eq "$(cat "$STATE_DIR/tk-new.title")" "ship the new intake flow" "(NEWSUBJ-OPENER) the question is the conversation's opener"
eq "$(cat "$STATE_DIR/tk-new.description")" "ship the new intake flow" "(NEWSUBJ-OPENER) …and its ask, unchanged"
# The conversation outlives a SUCCESSFUL engage and keeps a first reaction off
# the subject; the abort backstop is disarmed once the conversation is filed,
# so a clean engage files no second one. (The disarm's control; its arm is
# NEWSUBJ-ABORT below.)
eq "$(printf '%s\n' "$CALLED" | grep '^bd create' | grep -c -- '--deps tracks:')" 1 "(NEWSUBJ) a successful engage files exactly one conversation"

echo "# --new-subject one-shot without --rig is refused (no id prefix to derive a rig)"
run_fresh "some topic" --new-subject --no-input --no-attach
eq "$RC" 2 "(NEWSUBJ-NORIG) --new-subject --no-input without --rig exits 2"
has "$OUT" "needs --rig <name>" "(NEWSUBJ-NORIG) …naming the fault"
has "$OUT" "it is never inferred" "(NEWSUBJ-NORIG) …and that the rig is never guessed"
hasnt "$CALLED" "--metadata" "(NEWSUBJ-NORIG) …and no subject was created"

echo "# --new-subject and --subject are mutually exclusive"
run_fresh --new-subject --subject tk-subj --rig gc-toolkit --no-input --no-attach
eq "$RC" 2 "(NEWSUBJ-CONFLICT) --new-subject with --subject exits 2"
has "$OUT" "pass only one" "(NEWSUBJ-CONFLICT) …saying why"
hasnt "$CALLED" "--metadata" "(NEWSUBJ-CONFLICT) …and nothing created"

echo "# --rig without --new-subject is refused (an existing subject's rig comes from its id)"
run_fresh tk-subj --rig gc-toolkit --no-input --no-attach
eq "$RC" 2 "(NEWSUBJ-RIG-ALONE) --rig without --new-subject exits 2"
has "$OUT" "applies only with --new-subject" "(NEWSUBJ-RIG-ALONE) …naming the fault"

echo "# --new-subject with an unknown rig is refused before any create"
run_fresh "x" --new-subject --rig nope --no-input --no-attach
eq "$RC" 4 "(NEWSUBJ-BADRIG) an unknown --rig exits 4"
has "$OUT" "matches no rig" "(NEWSUBJ-BADRIG) …naming the unknown rig"
hasnt "$CALLED" "--metadata" "(NEWSUBJ-BADRIG) …and nothing created"

echo "# --new-subject one-shot with no subject text is refused"
run_fresh --new-subject --rig gc-toolkit --no-input --no-attach
eq "$RC" 2 "(NEWSUBJ-NOTITLE) a missing subject text exits 2"
has "$OUT" "needs the question" "(NEWSUBJ-NOTITLE) …naming the fault"
hasnt "$CALLED" "--metadata" "(NEWSUBJ-NOTITLE) …and nothing created"

echo "# --new-subject whose subject create fails aborts without spawning"
export SUBJ_CREATE_FAIL=1
run_fresh "doomed subject" --new-subject --rig gc-toolkit --no-input --no-attach
eq "$RC" 4 "(NEWSUBJ-CREATEFAIL) a failed subject create exits 4"
has "$OUT" "could not create the subject" "(NEWSUBJ-CREATEFAIL) …naming the fault"
hasnt "$CALLED" "session new" "(NEWSUBJ-CREATEFAIL) …and no sitting spawned"
hasnt "$CALLED" "--deps tracks:" "(NEWSUBJ-CREATEFAIL) …and no cleanup runs — nothing was created to clean up"
unset SUBJ_CREATE_FAIL

echo "# --new-subject whose post-create gate aborts still files the subject's one conversation"
# The subject is created before the gates that can still refuse the live engage
# (here an unknown --model, like the suspended, controller-down and unknown
# --template gates). An abort there must not leave the operator-origin subject
# with no conversation: nothing else puts the operator's question to them. So
# the backstop files the one conversation itself in the operator's queue (via
# cmd_open, carrying the opener) and hands the subject to it, so its tracks edge
# keeps a first reaction off the subject, exactly as a successful engage's does.
run_fresh "topic after a bad model" --new-subject --rig gc-toolkit --model bogus --no-input --no-attach
eq "$RC" 2 "(NEWSUBJ-ABORT) a post-create --model abort exits 2"
has "$(cat "$STATE_DIR/newsubj.metadata")" '"gc.origin":"operator"' "(NEWSUBJ-ABORT) the subject was already created (the abort is post-create)"
CONV_CREATE="$(printf '%s\n' "$CALLED" | grep '^bd create' | grep -- '--deps tracks:' | head -n1 || true)"
has "$CONV_CREATE" "topic after a bad model" "(NEWSUBJ-ABORT) …so the backstop files the subject's one conversation, carrying its opener"
eq "$(cat "$STATE_DIR/tk-newsubj.assignee" 2>/dev/null)" "" "(NEWSUBJ-ABORT) …and hands the subject to it"
has "$OUT" "waiting in the operator's queue" "(NEWSUBJ-ABORT) …and tells the operator it waits in their queue to engage"
hasnt "$CALLED" "session new" "(NEWSUBJ-ABORT) …and nothing was spawned"

echo "# --new-subject keeps a long, multiline question whole and titles it from its opening"
# A question is not a title: bd refuses a title over 500 bytes, so the question
# rides in the descriptions unchanged and the title is the label
# conversation_title derives from its opening.
LONG_Q="$(printf 'Why does the refinery hold siblings for a full pass when only one changed?\n\nContext:\n  - the merge queue waits on the slowest sibling  \n  - %s\n\nWhat would it take to land them on their own?' "$(printf 'x%.0s' $(seq 1 600))")"
run_fresh "$LONG_Q" --new-subject --rig gc-toolkit --no-input --no-attach
eq "$RC" 0 "(NEWSUBJ-LONG) a question longer than a bead title files, exit 0"
case "$(cat "$STATE_DIR/newsubj.description")" in
  "$LONG_Q"$'\n\n---\n'*) ok "(NEWSUBJ-LONG) the subject's description opens with the question, unchanged" ;;
  *) bad "(NEWSUBJ-LONG) the subject's description should open with the question unchanged (got: $(head -c 120 "$STATE_DIR/newsubj.description"))" ;;
esac
eq "$(cat "$STATE_DIR/tk-new.description")" "$LONG_Q" "(NEWSUBJ-LONG) …and the conversation's ask is the question, unchanged"
NS_TITLE="$(cat "$STATE_DIR/newsubj.title" 2>/dev/null || true)"
case "$NS_TITLE" in
  "Why does the refinery hold siblings for a full pass when only one changed? Context: - the merge queue"*"…") ok "(NEWSUBJ-LONG) the title is the question's opening on one line, cut with an ellipsis" ;;
  *) bad "(NEWSUBJ-LONG) the title should be the opening on one line (got: $NS_TITLE)" ;;
esac
[ "$(printf '%s' "$NS_TITLE" | wc -c | tr -d ' ')" -le 400 ] && ok "(NEWSUBJ-LONG) …within the title's byte cap" || bad "(NEWSUBJ-LONG) the title is $(printf '%s' "$NS_TITLE" | wc -c) bytes"
eq "$(cat "$STATE_DIR/tk-new.title")" "$NS_TITLE" "(NEWSUBJ-LONG) …and the conversation carries the same title"

echo "# --new-subject takes the question from --reason when no text is given"
run_fresh --new-subject --rig gc-toolkit --reason "$(printf 'first line\nsecond line')" --no-input --no-attach
eq "$RC" 0 "(NEWSUBJ-REASON) --new-subject --reason files, exit 0"
eq "$(cat "$STATE_DIR/newsubj.title")" "first line second line" "(NEWSUBJ-REASON) …titled from the question"
eq "$(cat "$STATE_DIR/tk-new.description")" "$(printf 'first line\nsecond line')" "(NEWSUBJ-REASON) …whose ask keeps its lines"

echo "# on a terminal, an engage that leaves the concern open hands the terminal to the conversation form"
SCRIPT_REAL="$(readlink -f "$SCRIPT" 2>/dev/null || printf '%s' "$SCRIPT")"
form_argv_is() { eq "$(printf '%s\n' "$FORM_ARGV" | paste -s -d'|' -)" "$1" "$2"; }
reset; run_engage_tty ''
eq "$RC" 0 "(FORM) a bare engage on a terminal runs the form"
form_argv_is "form|--helm|$SCRIPT_REAL|--models|claude-opus,claude-fable,codex-astra,codex-sol" "(FORM) …handed this script's path and the converse variants, the default first"
hasnt "$CALLED" "bd create" "(FORM) …and engage itself files nothing"
hasnt "$CALLED" "session new" "(FORM) …and starts nothing"
reset; run_engage_tty '' tk-subj
form_argv_is "form|--helm|$SCRIPT_REAL|--models|claude-opus,claude-fable,codex-astra,codex-sol|--subject|tk-subj" "(FORM-SUBJECT) a subject fills in the subject field"
reset; run_engage_tty '' tk-subj --model claude-fable
form_argv_is "form|--helm|$SCRIPT_REAL|--models|claude-opus,claude-fable,codex-astra,codex-sol|--subject|tk-subj|--model|claude-fable" "(FORM-MODEL) --model fills in the model"
reset; run_engage_tty '' tk-subj --no-attach
form_argv_is "form|--helm|$SCRIPT_REAL|--models|claude-opus,claude-fable,codex-astra,codex-sol|--subject|tk-subj|--no-attach" "(FORM-NOATTACH) --no-attach turns the form's attaching off, as it turns engage's off"
reset; run_engage_tty '' tk-gate --from tk-subj
form_argv_is "form|--helm|$SCRIPT_REAL|--models|claude-opus,claude-fable,codex-astra,codex-sol|--subject|tk-gate|--from|tk-subj" "(FORM-FROM) --from rides with the subject, so the form reads the gate from that bead"
reset; run_engage_tty '' tk-subj --model typo
eq "$RC" 2 "(FORM-MODEL-BAD) a --model no variant carries is refused on a terminal too, exit 2"
eq "$FORM_ARGV" "" "(FORM-MODEL-BAD) …before the form opens"
has "$OUT" "--model must be one of: claude-opus claude-fable codex-astra codex-sol (got 'typo')" "(FORM-MODEL-BAD) …naming the variants, as the flag-driven path does"
reset; run_engage_tty '' "$(printf 'draft the plan\nwith two lines')" --new-subject --rig gc-toolkit
form_argv_is "form|--helm|$SCRIPT_REAL|--models|claude-opus,claude-fable,codex-astra,codex-sol|--new-subject|--question|draft the plan|with two lines|--rig|gc-toolkit" "(FORM-NEWSUBJ) --new-subject opens a new topic, the text its question and --rig its rig"
hasnt "$CALLED" "--metadata" "(FORM-NEWSUBJ) …and nothing is created before the form saves it"
reset; run_engage_tty '' tk-subj --reason "a concern of its own" --no-attach
eq "$FORM_ARGV" "" "(FORM-CONCERN) a concern on the command line opens no form"
has "$CALLED" "bd create" "(FORM-CONCERN) …and files its conversation directly"
reset; run_engage_tty '' tk-subj --no-input --no-attach
eq "$FORM_ARGV" "" "(FORM-NOINPUT) --no-input opens no form on a terminal"
has "$CALLED" "session new gc-toolkit/gc-toolkit.converse-claude-opus --alias tk-conv" "(FORM-NOINPUT) …and takes the flag-driven path"
reset; FORM_BIN="$TMP/no-such-form" run_engage_tty '' tk-subj
eq "$RC" 3 "(FORM-MISSING) a terminal engage with no form built exits 3"
has "$OUT" "no helm-svc binary is built" "(FORM-MISSING) …saying the form is not built"
has "$OUT" "--no-input to start" "(FORM-MISSING) …and naming the flag-driven forms"
hasnt "$CALLED" "bd create" "(FORM-MISSING) …filing nothing"

echo "# attach: no conversation on a terminal opens the return list; a conversation id is engage's attach"
reset; rm -f "$FORM_ARGV_FILE"
set +e
OUT="$(GC_HELM_ASSUME_TTY=1 GC_HELM_FORM_BIN="$TMP/bin/form-stub" sh "$SCRIPT" attach </dev/null 2>&1)"; RC=$?
set -e
FORM_ARGV="$(cat "$FORM_ARGV_FILE" 2>/dev/null || true)"
eq "$RC" 0 "(ATTACH-LIST) a bare attach on a terminal runs the form"
form_argv_is "form|--helm|$SCRIPT_REAL|--models|claude-opus,claude-fable,codex-astra,codex-sol|--return" "(ATTACH-LIST) …on its return list"
set +e
OUT="$(sh "$SCRIPT" attach </dev/null 2>&1)"; RC=$?
set -e
eq "$RC" 2 "(ATTACH-NOTTY) a bare attach without a terminal exits 2"
has "$OUT" "gc-helm conversations" "(ATTACH-NOTTY) …naming the list"
reset
set +e
OUT="$(sh "$SCRIPT" attach tk-conv </dev/null 2>&1)"; RC=$?
set -e
CALLED="$(cat "$CALLS")"
eq "$RC" 0 "(ATTACH-ID) attach <conversation> exits 0"
has "$CALLED" "session new gc-toolkit/gc-toolkit.converse-claude-opus --alias tk-conv" "(ATTACH-ID) …holding a queued conversation in a sitting, as engage does"
has "$CALLED" "session attach gc-77" "(ATTACH-ID) …and attaching to it"

echo "# --skill files a NEW conversation whose ask is the lens brief, even with one queued"
# The lens brief is the new conversation's ask, which every sitting reads at its
# claim, so the skill reaches the sitting on any model with no per-skill
# template. The name is checked against the roster of the sitting that will
# spawn: its rig, and its model's converse agent.
run_fresh tk-subj --skill review-arch --no-input --no-attach
eq "$RC" 0 "(SKILL) --skill on a subject exits 0"
has "$CALLED" "skill list --agent gc-toolkit/gc-toolkit.converse-claude-opus" "(SKILL) the name is checked against the sitting's own roster (its rig and model)"
has "$CALLED" "bd create" "(SKILL) …a NEW conversation is filed, past the queued one"
hasnt "$OUT" "already open" "(SKILL) …deliberately, past the queue's join"
has "$CALLED" "--title review-arch lens" "(SKILL) …titled by the skill, so the board row says whose view it brings"
has "$CALLED" "look at tk-subj through the gc-toolkit.review-arch" "(SKILL) …its ask is the lens brief, the bare name resolved to the full one"
has "$CALLED" "Load that skill" "(SKILL) …which has the sitting load the skill"
has "$CALLED" "then WAIT for the operator" "(SKILL) …and, with no opener, frame through the lens and wait"
has "$CALLED" "session new gc-toolkit/gc-toolkit.converse-claude-opus --alias tk-new" "(SKILL) …then a sitting spawns for the new conversation"
hasnt "$CALLED" "session nudge" "(SKILL) …and the claude-opus sitting reads the lens from its ask, unkicked"
has "$OUT" "✓ converse-claude-opus with review-arch on new conversation" "(SKILL) the summary names the skill the sitting was seeded with"

# A city names the key it imports the pack under, so the sitting's agent is the
# one the roster names under that key, and its roster is read there.
STUB_BINDING=kit run_fresh tk-subj --skill review-arch --no-input --no-attach
eq "$RC" 0 "(SKILL-BINDING) --skill in a city that imports the pack under another key exits 0"
has "$CALLED" "skill list --agent gc-toolkit/kit.converse-claude-opus" "(SKILL-BINDING) …checking the name against that key's sitting"
has "$CALLED" "look at tk-subj through the gc-toolkit.review-arch" "(SKILL-BINDING) …and resolving it against that sitting's roster"

echo "# a full skill name resolves to exactly that skill"
run_fresh tk-subj --skill gc-toolkit.review-pm --no-input --no-attach
eq "$RC" 0 "(SKILL-FULL) a full --skill name exits 0"
has "$CALLED" "through the gc-toolkit.review-pm" "(SKILL-FULL) …and seeds exactly that skill"

echo "# with an opener, the lens brief leads and the opener follows it"
run_fresh tk-subj --skill review-arch --template discuss-broadly --no-input --no-attach
eq "$RC" 0 "(SKILL-TEMPLATE) --skill with --template exits 0"
case "$CALLED" in
  *"-d The operator engaged this sitting"*"says what to do first."*"talk through tk-subj broadly"*)
    ok "(SKILL-TEMPLATE) the ask is the lens brief, then the seed as the opener that says what to do first" ;;
  *) bad "(SKILL-TEMPLATE) the ask should be the lens brief followed by the seed (got: $CALLED)" ;;
esac
has "$CALLED" "--title review-arch lens: discuss broadly" "(SKILL-TEMPLATE) …and the title carries the skill, then the seed label"
run_fresh tk-subj --skill review-arch --reason "is the split justified" --no-input --no-attach
eq "$RC" 0 "(SKILL-REASON) --skill with --reason exits 0"
case "$CALLED" in
  *"-d The operator engaged this sitting"*"says what to do first."*"is the split justified"*)
    ok "(SKILL-REASON) the reason follows the brief as the opener" ;;
  *) bad "(SKILL-REASON) the ask should be the lens brief followed by the reason (got: $CALLED)" ;;
esac
has "$CALLED" "--title review-arch lens: is the split justified" "(SKILL-REASON) …and rides the title after the skill"

echo "# a codex sitting is checked against codex's roster, and reads the brief from its ask"
run_fresh tk-subj --skill review-arch --model codex-sol --no-input --no-attach
eq "$RC" 0 "(SKILL-CODEX) --skill with --model codex-sol exits 0"
has "$CALLED" "skill list --agent gc-toolkit/gc-toolkit.converse-codex-sol" "(SKILL-CODEX) the roster read is the codex sitting's"
has "$CALLED" "look at tk-subj through the gc-toolkit.review-arch" "(SKILL-CODEX) …its new conversation's ask is the lens brief"
hasnt "$CALLED" "session nudge" "(SKILL-CODEX) …and no opening turn carries it"

echo "# a name the roster does not carry is refused before anything is filed"
run_fresh tk-subj --skill nope --no-input --no-attach
eq "$RC" 2 "(SKILL-UNKNOWN) an unknown --skill exits 2"
has "$OUT" "unknown --skill 'nope'" "(SKILL-UNKNOWN) …naming the fault"
has "$OUT" "core.gc-work gc-toolkit.review-arch gc-toolkit.review-pm" "(SKILL-UNKNOWN) …and listing what the sitting carries, deduped"
hasnt "$CALLED" "bd create" "(SKILL-UNKNOWN) …nothing filed"
hasnt "$CALLED" "session new" "(SKILL-UNKNOWN) …nothing spawned"

echo "# a bare name two packs both carry is ambiguous until named in full"
export SKILL_AMBIG=1
run_fresh tk-subj --skill review-arch --no-input --no-attach
eq "$RC" 2 "(SKILL-AMBIG) an ambiguous bare --skill exits 2"
has "$OUT" "contributing.review-arch gc-toolkit.review-arch" "(SKILL-AMBIG) …naming both candidates"
hasnt "$CALLED" "bd create" "(SKILL-AMBIG) …nothing filed"
run_fresh tk-subj --skill gc-toolkit.review-arch --no-input --no-attach
eq "$RC" 0 "(SKILL-AMBIG) …and the full name settles it"
has "$CALLED" "through the gc-toolkit.review-arch" "(SKILL-AMBIG) …seeding the named one"
unset SKILL_AMBIG

echo "# a malformed or empty --skill is refused before the roster is read"
run_fresh tk-subj --skill 'review|arch' --no-input --no-attach
eq "$RC" 2 "(SKILL-BADNAME) a --skill carrying a metacharacter exits 2"
hasnt "$CALLED" "skill list" "(SKILL-BADNAME) …refused before the roster is read"
hasnt "$CALLED" "bd create" "(SKILL-BADNAME) …nothing filed"
run_fresh tk-subj --skill '' --no-input --no-attach
eq "$RC" 2 "(SKILL-BADNAME) an empty --skill exits 2"
run_fresh tk-subj --skill=review-arch --no-input --no-attach
eq "$RC" 0 "(SKILL-BADNAME) the --skill=<name> spelling is accepted"

echo "# --skill on an explicit conversation id is refused — its ask is already written"
run_fresh tk-conv --skill review-arch --no-input --no-attach
eq "$RC" 2 "(SKILL-CONVID) --skill with an explicit conversation id exits 2"
has "$OUT" "engage tk-subj --skill review-arch" "(SKILL-CONVID) …pointing at the bead it tracks"
hasnt "$CALLED" "bd create" "(SKILL-CONVID) …nothing filed"
hasnt "$CALLED" "session new" "(SKILL-CONVID) …nothing spawned"

echo "# a roster that will not read seeds the typed name unverified"
# The same fail-open reading engage takes for a model it cannot confirm: the
# operator's choice goes through, says it went unverified, and the brief tells
# the sitting to say so if it cannot load the skill.
export SKILL_ROSTER_BROKEN=1
run_fresh tk-subj --skill review-arch --no-input --no-attach
eq "$RC" 0 "(SKILL-UNREAD) an unreadable roster does not block the engage"
has "$OUT" "seeded unverified" "(SKILL-UNREAD) …it says the name went unverified"
has "$CALLED" "through the review-arch" "(SKILL-UNREAD) …and the brief carries the name as typed"
unset SKILL_ROSTER_BROKEN

echo "# --new-subject with --skill: the subject title is the opener after the brief"
run_fresh "weigh the renderer split" --new-subject --rig gc-toolkit --skill review-arch --no-input --no-attach
eq "$RC" 0 "(SKILL-NEWSUBJ) --new-subject with --skill exits 0"
# The lens brief is several lines, so the create is matched by its title alone.
has "$CALLED" "--title review-arch lens: weigh the renderer split" "(SKILL-NEWSUBJ) the conversation is titled by the skill, then the subject"
has "$CALLED" "look at tk-newsubj through the gc-toolkit.review-arch" "(SKILL-NEWSUBJ) …and briefed with the lens on the new subject"

echo "# after the attach returns, the tab says how the sitting it showed ended"
# gctk's watch stand-in, which engage runs beside each attach. It hands the
# hand-back read to gctk-handback, and engage's other gctk read, pr status,
# gets no answer from it, as with no gctk at all. The
# watch records its arguments, then exits $WATCH_EXIT saying $WATCH_SAYS on
# stderr, as a watch that detached the tab (0) or could not go on (1) does;
# with $WATCH_DIES it dies of engage's stop, as a watch stopped before it could
# handle the stop does; with neither it runs until engage stops it, as a watch
# on a sitting still going does. Each touches watch.running once engage's stop
# can no longer change how it ends, which is what $ATTACH_SEES_WATCH waits for.
{ printf '#!%s\n' "${BASH:-/usr/bin/env bash}"; cat; } > "$TMP/bin/gctk-watch" <<'WATCH'
[ "${1-} ${2-}" != "conversation handback" ] || exec gctk-handback "$@"
[ "${1-} ${2-}" = "session detach-when-ended" ] || exit 1
printf '%s\n' "$*" >> "$STATE_DIR/watch.calls"
if [ -n "${WATCH_EXIT:-}" ]; then
  trap '' TERM
  [ -z "${WATCH_SAYS:-}" ] || printf '%s\n' "$WATCH_SAYS" >&2
  : > "$STATE_DIR/watch.running"
  exit "$WATCH_EXIT"
fi
if [ -n "${WATCH_DIES:-}" ]; then
  : > "$STATE_DIR/watch.running"
  exec sleep 60
fi
trap 'kill "$nap" 2>/dev/null; printf "stopped\n" >> "$STATE_DIR/watch.calls"; exit 143' TERM
: > "$STATE_DIR/watch.running"
sleep 60 & nap=$!
wait "$nap"
WATCH
chmod +x "$TMP/bin/gctk-watch"
export GCTK_BIN="$TMP/bin/gctk-watch"
watch_calls() { paste -s -d'|' - < "$STATE_DIR/watch.calls" 2>/dev/null || true; }
fresh_watch() { rm -f "$STATE_DIR/watch.calls" "$STATE_DIR/watch.running"; }
# The attach returns once the tab's tmux client exits. A closed conversation is
# a sitting that ended under the tab, and the tab prints how it closed and the
# last hand-back it recorded; one back in the queue is a sitting cut short, and
# the tab prints that hand-back and how to take it up again; one its sitting
# still holds is one the operator detached from, and the tab prints how to
# re-attach.
HB_TEXT='tk-subj — the board redesign

Settled: the new layout is on for the operator, and the rest wait a week.'
HB_META=$(jq -nc --arg t "$HB_TEXT" '{"gc.handback":$t,"gc.handback_at":"2026-10-26T12:00:00Z"}')
# ended_with <close-reason> <metadata> — seed what tk-conv carries once its
# sitting has closed it.
ended_with() { printf '%s' "$1" > "$STATE_DIR/tk-conv.reason"; printf '%s' "$2" > "$STATE_DIR/tk-conv.meta"; }
reset; ended_with "settled the rollout" "$HB_META"
ATTACH_ENDS=closed run_engage tk-conv
eq "$RC" 0 "(ENDED) a sitting that ended under the tab exits 0"
has "$OUT" "The sitting on tk-subj has ended: conversation tk-conv closed (settled the rollout)." \
    "(ENDED) the tab says the sitting ended, and how its conversation closed"
has "$OUT" "Its last hand-back, recorded 2026-10-26T12:00:00Z:" "(ENDED) …then introduces the last hand-back"
has "$OUT" "$HB_TEXT" "(ENDED) …and prints the hand-back whole"
hasnt "$OUT" "Re-attach" "(ENDED) …offering no re-attach to a sitting that is gone"

reset; ended_with "settled" "$(jq -nc --arg t "$(printf 'tk-subj — label\n\nred\033[31m text\rover')" '{"gc.handback":$t}')"
ATTACH_ENDS=closed run_engage tk-conv
case "$OUT" in
  *"$(printf '\033')"*|*"$(printf '\r')"*) bad "(ENDED-CTRL) control bytes in a recorded hand-back are not printed to the terminal" ;;
  *) ok "(ENDED-CTRL) control bytes in a recorded hand-back are not printed to the terminal" ;;
esac
has "$OUT" "red[31m textover" "(ENDED-CTRL) …while its text is"

reset; ended_with "dismissed by the operator" '{}'
ATTACH_ENDS=closed run_engage tk-conv
has "$OUT" "conversation tk-conv closed (dismissed by the operator)." "(ENDED-NONE) a sitting that recorded no hand-back still says how it ended"
has "$OUT" "It recorded no hand-back." "(ENDED-NONE) …and that it left none"

reset; ended_with "settled the rollout" "$HB_META"
HANDBACK_STORE_DOWN=1 ATTACH_ENDS=closed run_engage tk-conv
eq "$RC" 0 "(ENDED-UNREAD) a sitting whose hand-back does not read still exits 0"
has "$OUT" "The sitting on tk-subj has ended: conversation tk-conv closed (settled the rollout)." "(ENDED-UNREAD) …saying how it ended"
has "$OUT" "Its last hand-back could not be read: gctk conversation handback tk-conv did not answer." "(ENDED-UNREAD) …and that its hand-back did not read"
hasnt "$OUT" "It recorded no hand-back." "(ENDED-UNREAD) …which is not a sitting that left none"

reset; ended_with "" "$HB_META"
ATTACH_ENDS=in_progress run_engage tk-conv
eq "$RC" 0 "(DETACHED) a tab the operator detached exits 0"
has "$OUT" "The sitting on tk-subj is still open (conversation tk-conv). Re-attach: gc-helm attach tk-conv" \
    "(DETACHED) a conversation still open says the sitting is still going, with the re-attach command"
hasnt "$OUT" "$HB_TEXT" "(DETACHED) …and prints no hand-back as if it had ended"

# Engage's bind leaves the status open until the sitting claims, so open alone
# does not say the conversation went back to the queue.
reset; ended_with "" "$HB_META"
ATTACH_ENDS=open run_engage tk-conv
has "$OUT" "The sitting on tk-subj is still open (conversation tk-conv). Re-attach: gc-helm attach tk-conv" \
    "(DETACHED-BOUND) an open conversation its sitting still holds is a sitting still going"

reset; ended_with "" "$HB_META"
ATTACH_ENDS=open ATTACH_HOLDER=human run_engage tk-conv
eq "$RC" 0 "(QUEUED-TAB) a sitting cut short under the tab exits 0"
has "$OUT" "The sitting on tk-subj has ended: conversation tk-conv is back in your queue. Take it up again: gc-helm engage tk-subj" \
    "(QUEUED-TAB) the tab says the conversation is back in the queue, with the command that takes it up"
has "$OUT" "Its last hand-back, recorded 2026-10-26T12:00:00Z:" "(QUEUED-TAB) …then introduces the last hand-back"
has "$OUT" "$HB_TEXT" "(QUEUED-TAB) …and prints it whole"
hasnt "$OUT" "Re-attach" "(QUEUED-TAB) …offering no re-attach to a session that no longer holds the conversation"

reset; ended_with "" "$HB_META"
ATTACH_FAIL=1 ATTACH_ENDS=open ATTACH_HOLDER=human run_engage tk-conv
has "$OUT" "conversation tk-conv is back in your queue" "(ATTACH-FAIL-QUEUED) an attach that failed because a sitting cut short already ended reports the ending"
hasnt "$OUT" "could not attach" "(ATTACH-FAIL-QUEUED) …instead of an attach to retry"

reset; ATTACH_ENDS=in_progress ATTACH_UNREADABLE=1 run_engage tk-conv
has "$OUT" "Could not read conversation tk-conv, so whether its sitting has ended is unknown" \
    "(UNREAD) a conversation that does not read back is reported as unknown, not as ended or open"

reset; ended_with "settled the rollout" "$HB_META"
ATTACH_FAIL=1 ATTACH_ENDS=closed run_engage tk-conv
has "$OUT" "The sitting on tk-subj has ended" "(ATTACH-FAIL-ENDED) an attach that failed because the sitting already ended reports the ending"
hasnt "$OUT" "could not attach" "(ATTACH-FAIL-ENDED) …instead of an attach to retry"

reset; ATTACH_FAIL=1 ATTACH_ENDS=in_progress run_engage tk-conv
has "$OUT" "could not attach to gc-77 — attach when ready: gc session attach gc-77" \
    "(ATTACH-FAIL-OPEN) an attach that failed on a sitting still going says so, as before"

reset; ended_with "settled the rollout" "$HB_META"
ATTACH_ENDS=closed run_engage tk-conv --no-attach
hasnt "$OUT" "has ended" "(NOATTACH-REPORT) --no-attach attaches nothing, so it reports no ending"

export LIVE_SITTINGS="gc-50=gc-toolkit/gc-toolkit.tk-conv"
reset; held tk-conv gc-toolkit/gc-toolkit.tk-conv; ended_with "settled the rollout" "$HB_META"
ATTACH_ENDS=closed run_engage tk-subj
has "$CALLED" "session attach gc-50" "(LIVE-ENDED) a tab attached to the live sitting it reused"
has "$OUT" "The sitting on tk-subj has ended: conversation tk-conv closed (settled the rollout)." \
    "(LIVE-ENDED) …reports its ending the same way"
unset LIVE_SITTINGS
reset

echo "# each attach engage makes runs gctk's watch beside it, which detaches the tab once the sitting has ended"
reset; fresh_watch; ended_with "" "$HB_META"
ATTACH_SEES_WATCH=1 ATTACH_ENDS=in_progress run_engage tk-conv
eq "$(sed -n 1p "$STATE_DIR/watch.calls" 2>/dev/null)" "session detach-when-ended tk-conv --session gc-77" \
    "(WATCH-SPAWNED) an attach to the sitting engage started runs the watch on its conversation and session"
has "$CALLED" "attach saw the watch running" "(WATCH-SPAWNED) …which runs while the tab is attached"
eq "$(watch_calls)" "session detach-when-ended tk-conv --session gc-77|stopped" "(WATCH-SPAWNED) …and is stopped once the attach returns"
hasnt "$OUT" "could not leave by itself" "(WATCH-SPAWNED) …saying nothing of it for a sitting still going"

export LIVE_SITTINGS="gc-50=gc-toolkit/gc-toolkit.tk-conv"
reset; fresh_watch; held tk-conv gc-toolkit/gc-toolkit.tk-conv
ATTACH_SEES_WATCH=1 ATTACH_ENDS=in_progress run_engage tk-subj
eq "$(watch_calls)" "session detach-when-ended tk-conv --session gc-50|stopped" \
    "(WATCH-HELD) an attach to the live sitting that holds the conversation runs the watch on that sitting's session"
has "$CALLED" "attach saw the watch running" "(WATCH-HELD) …while the tab is attached"
unset LIVE_SITTINGS

reset; fresh_watch; ended_with "settled the rollout" "$HB_META"
WATCH_EXIT=0 ATTACH_SEES_WATCH=1 ATTACH_ENDS=closed run_engage tk-conv
eq "$RC" 0 "(WATCH-DETACHED) a tab the watch detached once the sitting ended exits 0"
has "$OUT" "The sitting on tk-subj has ended: conversation tk-conv closed (settled the rollout)." \
    "(WATCH-DETACHED) …and prints the ending a detach by hand prints"
hasnt "$OUT" "could not leave by itself" "(WATCH-DETACHED) …with nothing about the watch"

WATCH_WHY="gctk session detach-when-ended: the clients on the city's tmux server did not read: no server running"
reset; fresh_watch; ended_with "settled the rollout" "$HB_META"
WATCH_EXIT=1 WATCH_SAYS="$WATCH_WHY" ATTACH_SEES_WATCH=1 ATTACH_ENDS=closed run_engage tk-conv
eq "$RC" 0 "(WATCH-FAILED) a watch that could not go on leaves the engage's exit as it was"
has "$OUT" "gc-helm: engage: this tab could not leave by itself once the sitting ended: $WATCH_WHY" \
    "(WATCH-FAILED) …and once the sitting reads ended, the tab says it could not leave by itself, and why"
reset; fresh_watch; ended_with "" "$HB_META"
WATCH_EXIT=1 WATCH_SAYS="$WATCH_WHY" ATTACH_SEES_WATCH=1 ATTACH_ENDS=open ATTACH_HOLDER=human run_engage tk-conv
has "$OUT" "this tab could not leave by itself once the sitting ended: $WATCH_WHY" \
    "(WATCH-FAILED-QUEUED) …as it does for a sitting cut short"
reset; fresh_watch; ended_with "" "$HB_META"
WATCH_EXIT=1 WATCH_SAYS="$WATCH_WHY" ATTACH_SEES_WATCH=1 ATTACH_ENDS=in_progress run_engage tk-conv
hasnt "$OUT" "could not leave by itself" "(WATCH-FAILED-OPEN) a tab left on a sitting still going says nothing of its watch"
hasnt "$OUT" "did not read" "(WATCH-FAILED-OPEN) …and the watch's own output never reaches the tab"
reset; fresh_watch; ended_with "settled the rollout" "$HB_META"
WATCH_EXIT=1 WATCH_SAYS="$WATCH_WHY" ATTACH_SEES_WATCH=1 ATTACH_FAIL=1 ATTACH_ENDS=closed run_engage tk-conv
hasnt "$OUT" "could not leave by itself" "(WATCH-FAILED-ATTACH) an attach that failed had no tab to leave, so says nothing of its watch"
reset; fresh_watch; ended_with "settled the rollout" "$HB_META"
WATCH_EXIT=1 ATTACH_SEES_WATCH=1 ATTACH_ENDS=closed run_engage tk-conv
has "$OUT" "this tab could not leave by itself once the sitting ended: its watch exited 1" \
    "(WATCH-SILENT) a watch that failed saying nothing is reported by its exit"
reset; fresh_watch; ended_with "settled the rollout" "$HB_META"
WATCH_DIES=1 ATTACH_SEES_WATCH=1 ATTACH_ENDS=closed run_engage tk-conv
hasnt "$OUT" "Terminated" "(WATCH-KILLED) a watch engage's stop ended before it could handle it leaves no notice of its end in the tab"
hasnt "$OUT" "could not leave by itself" "(WATCH-KILLED) …and is no failure of the watch"

reset; fresh_watch; ended_with "settled the rollout" "$HB_META"
GCTK_BIN="$TMP/no-such-gctk" ATTACH_ENDS=closed run_engage tk-conv
has "$CALLED" "session attach gc-77" "(WATCH-NONE) with no gctk the tab attaches as it would alone"
has "$OUT" "this tab could not leave by itself once the sitting ended: no gctk binary was found to watch it" \
    "(WATCH-NONE) …and once the sitting reads ended, says no gctk was there to watch it"
eq "$(watch_calls)" "" "(WATCH-NONE) …running no watch"

reset; fresh_watch; ended_with "settled the rollout" "$HB_META"
ATTACH_ENDS=closed run_engage tk-conv --no-attach
eq "$(watch_calls)" "" "(WATCH-NOATTACH) --no-attach attaches nothing, so it runs no watch"
reset

# --- what holds the bead -------------------------------------------------------
# The stub answers `gctk pr status --json` with $GCTK_REASONS as its
# reasons, the one list engage reads.
{ printf '#!%s\n' "${BASH:-/usr/bin/env bash}"; cat; } > "$TMP/bin/gctk-stub" <<'GCTK'
printf '%s\n' "$*" >> "$STATE_DIR/gctk.calls"
[ -z "${GCTK_REASONS_FAIL:-}" ] || exit 2
printf '{"status":"needs-attention","held":[],"reasons":%s}\n' "${GCTK_REASONS:-[]}"
GCTK
chmod +x "$TMP/bin/gctk-stub"
export GCTK_BIN="$TMP/bin/gctk-stub"
ONE_GATE='[{"held":"gate","id":"tk-gate","title":"Approve the rollout"}]'
gctk_calls() { cat "$STATE_DIR/gctk.calls" 2>/dev/null || true; }
fresh_gctk() { rm -f "$STATE_DIR/gctk.calls"; }

echo "# a blocker a person has to clear is named beside the gate, with how to engage it"
export GATE_WAITERS='[{"id":"tk-rework","status":"open","dependency_type":"blocks"}]'
export GCTK_REASONS='[{"held":"gate","id":"tk-gate","title":"Approve the rollout"},{"held":"blocked","id":"tk-dec","title":"keep the old flag?"}]'
export HAVE_CONV=0
fresh_gctk; run_fresh tk-subj --no-attach --no-input
has "$OUT" 'tk-subj is held by tk-dec ("keep the old flag?"), which a person has to clear. To engage it: gc-helm engage tk-dec' "(HOLD-BLOCKER) an engage that asks nothing names it too"

echo "# the PR's own review threads are named, and engaging the PR is how to act on them"
export GCTK_REASONS='[{"held":"review","id":"","title":"2 review threads wait on the city'"'"'s answer"},{"held":"gate","id":"tk-gate","title":"Approve the rollout"}]'
fresh_gctk; run_fresh tk-subj --no-attach --no-input
has "$OUT" "tk-subj is held (held: review): 2 review threads wait on the city's answer" "(HOLD-REVIEW) an engage that asks nothing names the threads"
export GCTK_REASONS='[{"held":"review","id":"","title":"2 review threads wait on the city'"'"'s answer"}]'

echo "# an engage that asks nothing names what holds the bead"
export GATE_WAITERS='[{"id":"tk-rework","status":"open","dependency_type":"blocks"}]'
export GCTK_REASONS="$ONE_GATE" HAVE_CONV=1
fresh_gctk; run_fresh tk-subj --no-attach --no-input
eq "$RC" 0 "(HOLD-NOINPUT) --no-input on a held bead exits 0"
has "$OUT" 'tk-subj is held by human gate tk-gate ("Approve the rollout"). To answer it: gc-helm engage tk-gate --from tk-subj' "(HOLD-NOINPUT) …naming the gate and how to engage it from the bead"
hasnt "$(cat "$TMP/err")" "is held by human gate" "(HOLD-NOINPUT) …on stdout, all the board's route returns from an engage that exits 0"
has "$CALLED" "session new gc-toolkit/gc-toolkit.converse-claude-opus --alias tk-conv" "(HOLD-NOINPUT) …and carrying on with the bead's conversation"
hasnt "$CALLED" "--type replies-to" "(HOLD-NOINPUT) …which answers no gate unasked"
fresh_gctk; run_fresh tk-subj --reason "a distinct concern" --no-attach
has "$OUT" "tk-subj is held by human gate tk-gate" "(HOLD-REASON) a concern on the argv names the gate too"
fresh_gctk; run_fresh_tty '' tk-subj --reason "a distinct concern" --no-attach
has "$OUT" "tk-subj is held by human gate tk-gate" "(HOLD-REASON) …on a terminal as well, where a concern on the argv opens no form"
export GCTK_REASONS='[{"held":"gate","id":"tk-g1","title":"first"},{"held":"gate","id":"tk-g2","title":"second"}]'
fresh_gctk; run_fresh tk-subj --no-attach --no-input
has "$OUT" 'human gate tk-g1 ("first")' "(HOLD-NOINPUT) each gate is named"
has "$OUT" 'human gate tk-g2 ("second")' "(HOLD-NOINPUT) …the second too"
export GCTK_REASONS='[]'
fresh_gctk; run_fresh tk-subj --no-attach --no-input
hasnt "$OUT" "is held" "(HOLD-NOINPUT) nothing holding it says nothing"
export GCTK_REASONS="$ONE_GATE"

echo "# an engage pointed at a gate or a conversation does not look for others"
fresh_gctk; run_fresh tk-gate --no-attach --no-input
eq "$(gctk_calls)" "" "(HOLD-POINTED) a gate named on the argv reads nothing else that holds"
hasnt "$OUT" "is held by human gate" "(HOLD-POINTED) …and names none"
fresh_gctk; run_fresh tk-conv --no-attach --no-input
eq "$(gctk_calls)" "" "(HOLD-CONVID) a conversation named on the argv reads nothing that holds"

echo "# a read that does not answer is said, and stops nothing"
export GCTK_REASONS_FAIL=1
fresh_gctk; run_fresh tk-subj --no-attach --no-input
eq "$RC" 0 "(HOLD-UNREAD) a reader that fails does not stop the engage"
has "$OUT" "could not read what holds tk-subj" "(HOLD-UNREAD) …which says so"
hasnt "$(cat "$TMP/err")" "could not read what holds" "(HOLD-UNREAD) …on stdout, as what holds it is"
has "$CALLED" "session new gc-toolkit/gc-toolkit.converse-claude-opus --alias tk-conv" "(HOLD-UNREAD) …and goes on"
unset GCTK_REASONS_FAIL
GCTK_BIN=none run_fresh tk-subj --no-attach --no-input
has "$OUT" "could not read what holds tk-subj" "(HOLD-NOBIN) no gctk says the same"
eq "$RC" 0 "(HOLD-NOBIN) …and exits 0"
_hold_saved_bin="$GCTK_BIN"; unset GCTK_BIN
run_fresh tk-subj --no-attach --no-input
has "$OUT" "could not read what holds tk-subj" "(HOLD-NOBIN) a city root with no gctk built says the same"
mkdir -p "$TMP/city/.gc/services/gctk/bin"
cp "$TMP/bin/gctk-stub" "$TMP/city/.gc/services/gctk/bin/gctk"
GC_CITY_PATH="$TMP/city" run_fresh tk-subj --no-attach --no-input
has "$OUT" "tk-subj is held by human gate tk-gate" "(HOLD-CITYBIN) with no GCTK_BIN, engage reads the gctk the city deployed"
export GCTK_BIN="$_hold_saved_bin"

echo "# the real definition over an anchor, its rework and the gate on the rework"
if [ -x "$TMP/gctk" ]; then
  { printf '#!%s\n' "${BASH:-/usr/bin/env bash}"; printf 'GC_NO_API=1 STUB_WALK=1 exec "%s/gctk" "$@"\n' "$TMP"; } > "$TMP/bin/gctk-real"
  chmod +x "$TMP/bin/gctk-real"
  export GCTK_BIN="$TMP/bin/gctk-real"
  REWORK_EDGE='{"id":"tk-rework","title":"fix the check","status":"open","issue_type":"task","dependency_type":"blocks"}'
  GATE_EDGE='{"id":"tk-gate","title":"Approve the rollout","status":"open","issue_type":"gate","await_type":"human","dependency_type":"blocks"}'
  DECISION_EDGE='{"id":"tk-dec","title":"keep the old flag?","status":"open","issue_type":"decision","dependency_type":"blocks"}'
  export HAVE_CONV=0
  export WALK_EDGES='{"tk-subj":['"$REWORK_EDGE"'],"tk-rework":['"$GATE_EDGE"']}'
  run_fresh tk-subj --no-attach --no-input
  has "$OUT" 'tk-subj is held by human gate tk-gate ("Approve the rollout"). To answer it: gc-helm engage tk-gate --from tk-subj' "(HOLD-REAL) a gate on the rework the anchor waits on is offered"
  export WALK_EDGES='{"tk-subj":['"$REWORK_EDGE"','"$DECISION_EDGE"'],"tk-rework":['"$GATE_EDGE"']}'
  run_fresh tk-subj --no-attach --no-input
  has "$OUT" 'tk-subj is held by tk-dec ("keep the old flag?"), which a person has to clear.' "(HOLD-REAL) a decision the anchor waits on is offered beside the gate"
  OTHER_PR_EDGE='{"id":"tk-other","title":"the PR the rework builds on","status":"open","issue_type":"task","metadata":{"merge_result":"pull_request_pending","pr_head_sha":"h","pr_github_read":"{\"pr\":{\"head\":\"h\",\"state\":\"OPEN\",\"draft\":false},\"conversation\":{\"approvers\":[],\"requesters\":[]}}","pr.machine":"settled@h@2026-10-27T00:00:00Z"},"dependency_type":"blocks"}'
  export WALK_EDGES='{"tk-subj":['"$REWORK_EDGE"'],"tk-rework":['"$OTHER_PR_EDGE"']}'
  run_fresh tk-subj --no-attach --no-input
  has "$OUT" 'tk-subj waits on the PR of tk-other ("the PR the rework builds on"), which holds it until that PR merges. To engage it: gc-helm engage tk-other' "(HOLD-REAL) another open PR the rework waits on is offered as the PR it waits on"
  # The conversation form reads the subject through the conversations verb, and
  # lists each hold that has an id as a row whose choice makes it the subject.
  reset; set +e
  OUT="$(sh "$SCRIPT" conversations tk-subj --json </dev/null 2>"$TMP/err")"; RC=$?
  set -e
  eq "$(printf '%s' "$OUT" | jq -c '[.holds[]? | select(.id == "tk-other") | .title]' 2>/dev/null)" '["the PR the rework builds on"]' \
    "(HOLD-REAL) …and the form's read names it as a hold, by its id"
  eq "$RC" 0 "(HOLD-REAL) …in a read that exits 0"
  export WALK_EDGES='{"tk-subj":['"$REWORK_EDGE"'],"tk-rework":[{"id":"tk-gate","status":"closed","issue_type":"gate","await_type":"human","dependency_type":"blocks"}]}'
  run_fresh tk-subj --no-attach --no-input
  hasnt "$OUT" "is held" "(HOLD-REAL) resolving the gate clears the offer"
  hasnt "$OUT" "could not read" "(HOLD-REAL) …on a read that answered"
  export WALK_EDGES='{"tk-subj":[{"id":"tk-c","status":"open","issue_type":"task","assignee":"human","dependency_type":"tracks"}]}'
  run_fresh tk-subj --no-attach --no-input
  hasnt "$OUT" "is held" "(HOLD-REAL) a conversation tracking the anchor offers nothing"
  unset WALK_EDGES
else
  bad "(HOLD-REAL) gctk did not build; the real definition was NOT exercised — $(tail -3 "$TMP/gctk-build.log" | tr '\n' ' ')"
fi
unset GCTK_BIN GCTK_REASONS GATE_WAITERS HAVE_CONV
reset

echo
echo "gc-helm engage: $PASS passed, $FAIL failed"
[ "$FAIL" -eq 0 ]
