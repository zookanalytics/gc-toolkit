#!/usr/bin/env bash
# Hermetic test for converse-signoff.sh, a sitting's sign-off.
#
# A sitting holds one conversation, a task that tracks its subject and replies
# to each human gate it answers. A ruled sign-off routes the ruling's rework,
# writes the subject's headline, resolves each open gate the conversation
# replies to and reads each back, closes the conversation and draws the
# visit's PR comment again. It records the ruling and
# each act it takes on the conversation as the visit's actions. A cut-short one
# writes the headline, leaves every gate open and hands the conversation back to
# the operator's queue.
#
# Covered (specs/tk-0ur8r9p/design.md sections 7 and 12):
#   (USAGE, NOT-CONV, UNREAD, SUBJECT) refusals before any write
#   (ONLY-REPLIED) the acceptance case: the sign-off resolves only the gate its
#             conversation replies to, and leaves the recommendation's gate open
#   (ALREADY, EARLIER) a gate cleared before the sign-off, or reached first by
#             another answer, keeps that answer, and the sign-off reports it
#   (SHARED)  a gate about two beads: one resolve releases both, and the record
#             and headline go on the subject alone
#   (EPIC)    a member's gate answered from the epic's sitting
#   (EPIC-PR*, SHARED-PR*, RELEASED-UNREAD) a gate the ruling answers that
#             releases an open PR other than the subject puts that PR's
#             question to the ruling: the rework or the retirement acts on that
#             PR, --pr-anchor names the one it acts on when the ruling reaches
#             more than one, the re-run of an attempt that stopped after
#             resolving the gate acts on the same PR, and a release that does
#             not read stops the sign-off before any write
#   (RECORD*, RETIRED-RERUN*) the PR an answer acts on is recorded on the
#             conversation before it acts, and a re-run of the same ruling acts
#             on that PR even once its retirement has closed it, never falling
#             back to the subject; a re-run that answers differently is not
#             bound by the record
#   (RIG*)    the rework or the retirement runs in the rig of the PR it acts
#             on, its store, pool and checkout, when a gate in another rig's
#             store releases that PR, and a PR whose rig cannot be resolved
#             stops the sign-off before any write
#   (LEAVE)   a gate the ruling leaves owed stays open
#   (RULED-NOTE*) the ruling is appended to the subject's notes under a
#             `## Ruled` heading that names the conversation, through gctk
#             bead note, a subject in the city's own store included, after the
#             headline and before any gate is answered, by a sign-off and by an
#             answer alike; a re-run writes it once, a note appended after it
#             since included, a refused note stops the sign-off with every gate
#             open, and a cut-short sign-off writes none
#   (UNCLOSED, HEADLINE) a gate that does not close or a headline that does not
#             land stops the sign-off before the conversation closes
#   (ARMED)   a ruling on an armed subject resolves its gate, which is what
#             lets the arm send it, writes no route and leaves the arm
#   (CLOSER*) a ruling that leaves the subject waiting on work the sitting sent
#             writes the subject's close brief and arms its validating closer
#             in the subject's own rig, after the headline and before any gate
#             is answered, on a turn that does not sign off as well; a subject
#             held for placement has each spelling of hold:mayor lifted in one
#             write there once the arm stands, still before any gate is
#             answered, and one that carries none has no label removed; it asks
#             for the brief before any write, a re-run writes neither again, a
#             brief, an arm or a lift that does not land, or labels that do not
#             read once the arm stands, stop the sign-off with every gate open,
#             a refused lift names the lift by hand, a re-run after it lifts
#             the hold alone, and a wait that does not read stops it before any
#             write; the brief is appended unless the subject's latest brief,
#             which ends at the notes the arm and its clearing append, is
#             already this one, held on the same work, so a re-run after the
#             arm landed writes it no second time, and the same words in a
#             sitting's notes, in a brief held on other work, under a later
#             brief or at the start of a longer one do not stand for it; a
#             ruling made once the arm has sent the closer arms it again,
#             reading no run, and writes no second brief; no closer is armed
#             for a wait on a gate or in another store, for a subject that
#             something else sends on (an arm of another dispatch, a route, an
#             assignee, an epic, an open PR), or for one at a status other than
#             open, which arm refuses, where a brief is refused; a ruling that
#             takes a recommendation with no formula is asked for the brief
#             and arms the closer as any other ruling does, and arms none
#             beside an assignee; a subject in the city's own store is
#             refused, since no pool runs its closer
#   (OPEN-PR, REWORK*, RETIRE*) a ruling on an open PR answers --rework,
#             --no-rework or --retire; the rework or the retirement runs first,
#             and one that fails writes nothing else, so the gate keeps holding
#             the merge; the same sign-off run again once the PR has closed
#             acts on nothing, and the conversation keeps the action the first
#             attempt recorded; the rework is recorded under its ruling once it
#             is filed, a record the store refuses stops the sign-off before
#             the headline, a recorded rework that does not read stops a re-run
#             before any write, and a re-run once it has closed, with the PR
#             still open, files no second rework; a re-run whose record names
#             the PR and no rework, after an attempt whose record of its rework
#             the store refused, sends the ruling to the writer again, which
#             finds that ask by its source and reason, and records it, while
#             it is open and once it has closed
#   (ANSWER*) a ruling on a turn that does not sign off answers only the gates
#             it names, after the same rework or retirement, and leaves the
#             conversation open for the sign-off
#   (ANSWER-ROUTE) the writer leaves a routed, armed subject's route and arm as
#             they are, and the continue step's own withdrawal, run before the
#             answer, leaves none for the answer to release the subject to
#   (REVIEW-PR*) a review whose subject is an open PR answers a landed
#             Delivery's gate before the sign-off: each call under its ruling
#             gives the PR's answer, the first carries out a rework or a
#             retirement and the later ones act on the PR it recorded, and the
#             subject's gate, which holds the merge, waits for the sign-off, or
#             on a close that retires the PR, for a call of its own; a call
#             under another PR's ruling leaves the subject's PR standing, and
#             its outcome carries the subject's Approve clause
#   (CUT-SHORT*) the hand-back is one write guarded on the holder and the
#             status, and a conversation that reads closed, before that write or
#             because a dismiss closed it first, stays closed
#   (RERUN)   a re-run after a sign-off changes nothing
#   (TWO-CONV) two conversations on one PR, each holding with a gate of its
#             own: the first ruling resolves only its own gate, so the merge
#             stays held until the second ruling
#   (ACCEPT*) a ruling that takes the subject's recommendation hands its gate
#             to Accept's writer after every other write but the close, never
#             resolving it itself; it is refused before any write when the
#             ruling does not answer that gate, answers a gate under the key
#             that blocks another bead (an epic's member) and not the subject's
#             own, or leaves unanswered a gate Accept would answer, the subject
#             carries no recommendation, or another gate holds the subject; a
#             take Accept does not complete stops the sign-off, and an answer that
#             reached the gate first stands; each --var reaches Accept's writer,
#             and one without --accept, or not <key>=<value>, is refused
#   (STAY*)   a sitting the operator asked to stay, in a rig's store, records
#             the stay as its first write, runs the sign-off's writes, then
#             leaves the conversation open under its sitting, waiting on one
#             gctk:needs-review gate: the open one the sitting filed for work
#             it sent, kept with none filed beside it, or else the one the
#             call files through gctk gate create on the piece it sends, the
#             PR its --rework sends back or the subject its --accept
#             dispatches, after the ask, the headline's edges, the gate
#             answers and Accept; a staying: line names that gate, then the
#             guarded status write, with no edge onto the work, the ask or a
#             --waiting-on bead, and no close or PR comment; a stay on work
#             that opens no PR, on the subject and on the PR whose merge the
#             conversation holds is taken; a call that sends nothing on a
#             conversation with no open gate is refused before any write,
#             naming the command that files the gate, and saying the work is
#             back when a gate the sitting filed has closed with no stay
#             naming it and after the last hand-back; a piece in another store
#             is refused before any write, and so is a caller under another
#             alias, whether or not the stay keeps a gate its sitting filed; a
#             gate the verb refuses or fails after the send stops the call
#             with its first line newest, and so does a refused line or status
#             write, and the same call run again finishes the stay, keeping
#             the gate it finds open; a rework stay run again once its rework
#             has closed files no second rework, and once the PR has closed
#             names the PR with no gate; a wait on the subject itself is
#             refused; a stay's --waiting-on on the epic's own member reaches
#             the headline as an ending sign-off's does; the return closes the
#             conversation; and the refusals of a stay in every store, beside
#             --answer, with no ruling, of more than one line, ending as the
#             line that names what it waits on, and in the operator's queue,
#             and a store or waits that do not read, write nothing
#   (CITY-STAY*) in the city's own store, which the landing order does not
#             read, the stay waits on its work through an edge, as before the
#             gate, and files no gate: the line names the work and the
#             conversation waits on each bead of it, the rework the call files
#             included, read back as this conversation's; re-runs, a second
#             stay and stops at a gate or an edge as before; and the stays it
#             refuses before any write: from a caller under another alias,
#             with no work, beside --accept with no work, on the subject, on
#             its own conversation, on work in another store, on a gate alone,
#             on work that waits on the conversation, at any depth and through
#             any kind of bead; and a member of the subject is the
#             conversation's wait alone
#   (APPROVE*) a PR a ruling leaves standing whose status (gctk pr status)
#             reads needs-review with no approval standing, or does not read, is
#             named in the headline, the close reason and the reminder, and
#             printed with its link, read before the first write and from the
#             bead as it stands, past a supervisor's copy that trails it; one
#             merging, working or needing attention asks for no Approve yet; a
#             PR on the pending record is answered for and read the same way;
#             one whose status names an approval standing beside a request for
#             changes asks for no Approve, and its line names whose request
#             holds it; a request beside no approval is named on the line that
#             asks for it; a status with no conditions asks for it; several are
#             counted in the headline and named in the reminder's actions, so it
#             stays under the real cap; a host with no timeout tool makes no
#             status read; a PR the ruling reworks or retires is not named
#
# Runs the REAL converse-signoff.sh over the compiled fake gc of
# test-harness.sh, linked into a stub pack beside the libraries it sources and
# stub pack scripts, from a cwd outside any checkout. The sign-off finds every
# script it runs beside itself, so no real pack script is reached. Whether a gate still holds the
# anchor's merge is read by the REAL finalize-gate.sh over the same store, the
# rig of a PR the ruling acts on by the REAL bead-store.sh over the fake's rig
# list, and the rig whose pool runs the subject's validating closer by the REAL
# rig-map.sh over the same list: rig-a carries the prefix tk, rig-b the prefix
# rb, and the city's own row the prefix hq. That pool is the one the REAL
# resolve-route.sh finds in the fake's roster, where each rig runs the pack
# under the binding gc-toolkit.
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SCRIPT="$HERE/converse-signoff.sh"
TMP="$(mktemp -d "${TMPDIR:-/tmp}/gctk-converse-signoff-test.XXXXXX")"
trap 'rm -rf "$TMP"' EXIT

# The shared harness: the compiled fake gc over one store, which logs every
# call to $STUB_GC_LOG.
# shellcheck source=test-harness.sh
. "$HERE/test-harness.sh"
harness_init

[ -f "$SCRIPT" ] && ok "converse-signoff.sh present" || bad "converse-signoff.sh missing at $SCRIPT"

# ST holds what the stand-ins below read and record beside the store.
ST="$TMP/state"
mkdir -p "$ST" "$TMP/rig/assets/scripts" "$TMP/cwd"

# CALLS is the fake's log, to which the stand-ins append what they do. WRITES
# matches the lines of it that write, which are what a case counts and reads:
# the store's writes, and the stand-ins' own lines.
CALLS="$STUB_GC_LOG"
WRITES='^(bd (create|update|close|comment|dep (add|remove)|gate )|gctk |converse-rework|pr-dispose|pr-sitting-comment)'
export CALLS WRITES ST

# --- gh stub ------------------------------------------------------------------
# `api ... user` names the city's login. Every call is logged to $GH_CALLS with
# how many writes came before it. GH_DOWN fails every call, and GH_USER_DOWN=<code>
# makes the login read exit with that code and print nothing.
{ _stub_shebang; cat; } > "$BIN/gh" <<'GH'
printf 'writes=%s %s\n' "$(grep -c -E "$WRITES" "$CALLS" 2>/dev/null)" "$*" >> "$GH_CALLS"
[ -n "${GH_DOWN:-}" ] && { echo "gh: network down" >&2; exit 1; }
case "$*" in
  *" user "*)
    [ -n "${GH_USER_DOWN:-}" ] && exit "$GH_USER_DOWN"
    echo city-bot ;;
esac
exit 0
GH

# --- gctk stub -----------------------------------------------------------------
# `pr status <bead> --json` answers the status $ST/status-<bead> holds, or
# needs-review when none is set, and the conditions array
# $ST/conditions-<bead> holds, as a PR on the pending record carries them,
# with no conditions key when none is set, as on the old record. Every call is
# logged to $GCTK_CALLS with how many writes came before it, and GCTK_DOWN fails
# every status read.
#
# `bead accept --dry-run` reads the subject's recommendation as the verb does
# and logs no write. `bead accept` leaves the store as Accept's writer would,
# per ACCEPT_DOES: take (the default) answers the question the recommendation
# names with an Accept's answer and clears the recommendation; refuse writes
# nothing, as a run refused at the lock does; other finds the question answered
# first; taken finds that the board's Accept took it first; stuck answers the
# question and stops before its clear. It logs its call to $CALLS. Both record
# the scripts directory they were given, which the sign-off names as its own.
#
# The sign-off never disarms. A sitting's own block does, through gctk bead
# disarm, before an answer that sends the subject elsewhere, and (ANSWER-ROUTE)
# runs that block from the continue step over this store. The sign-off arms the
# subject's validating closer through gctk bead arm, and each of those verbs also
# logs its call to $CALLS, the store it was pinned to among it. ARM_FAIL makes
# the arm write nothing and exit 1, as a refused arm does. The arm and the
# disarm each append the note the real ones append, so a case sees the notes
# that follow a close brief in a real store.
#
# bead takeaway appends the headline to the bead's notes under the heading the
# takeaway writes, naming --by, unless TAKEAWAY_FAIL refuses it with nothing
# written: one update, which exits 4 when the store
# refuses it (the takeaway package's TestARefusedUpdateFailsTheVerb holds the
# real one to that), then each --waiting-on as a blocks edge from the bead onto
# it, exiting 4 once the rest is written when the store refuses one.
#
# bead note appends the note as the note verb does, in one append, and exits 1
# with nothing written when the store refuses it.
{ _stub_shebang; cat; } > "$BIN/gctk" <<'GCTK'
printf 'writes=%s %s\n' "$(grep -c -E "$WRITES" "$CALLS" 2>/dev/null)" "$*" >> "$GCTK_CALLS"
[ -n "${GCTK_DOWN:-}" ] && [ "${1:-} ${2:-}" = "pr status" ] && { echo "gctk: could not read the store" >&2; exit 2; }
case "${1:-} ${2:-}" in
  "bead takeaway")
    printf 'gctk %s\n' "$*" >> "$CALLS"
    [ -n "${TAKEAWAY_FAIL:-}" ] && { echo "takeaway refused" >&2; exit 2; }
    _by=host; _p=""
    for a in "$@"; do [ "$_p" = --by ] && _by="$a"; _p="$a"; done
    gc bd update "$3" --append-notes "## Takeaway ($_by, 2026-11-09T12:00:00Z)
$4" >/dev/null \
      || { echo "gctk bead takeaway: could not write the headline on $3" >&2; exit 4; }
    _miss=""; _p=""
    for a in "$@"; do
      if [ "$_p" = --waiting-on ] && ! gc bd dep add "$3" "$a" --type blocks >/dev/null; then
        echo "gctk bead takeaway: could not wire --waiting-on $a" >&2; _miss=1
      fi
      _p="$a"
    done
    [ -z "$_miss" ] || exit 4 ;;
  "bead note")
    printf 'gctk %s\n' "$*" >> "$CALLS"
    gc bd update "$3" --append-notes "$4" >/dev/null \
      || { echo "gctk bead note: the note did not land on $3's notes, so nothing was written" >&2; exit 1; } ;;
  "pr status")
    _s=needs-review; [ -f "$ST/status-$3" ] && _s=$(<"$ST/status-$3")
    _c=""; [ -f "$ST/conditions-$3" ] && _c=",\"conditions\":$(<"$ST/conditions-$3")"
    printf '{"status":"%s","held":[],"reasons":[]%s}\n' "$_s" "$_c" ;;
  "bead disarm")
    printf 'gctk %s\n' "$*" >> "$CALLS"
    gc bd update "$3" --unset-metadata gc.dispatch_when_ready --unset-metadata gc.dispatch_when_ready_args \
      --append-notes "deferred-dispatch: dispatch record cleared at 2026-11-09T12:00:00Z: disarmed by test" >/dev/null
    echo "disarmed $3" ;;
  "bead arm")
    printf 'gctk %s\n' "$*" >> "$CALLS"
    [ -n "${ARM_FAIL:-}" ] && { echo "gctk bead arm: the arm on $3 was not written: simulated" >&2; exit 1; }
    _t=""; _f=""; _r=""; _p=""
    for x in "$@"; do
      [ "$_p" = "--target" ] && _t="$x"
      [ "$_p" = "--on" ] && _f="$x"
      [ "$_p" = "--reason" ] && _r="$x"
      _p="$x"
    done
    _j='[]'; [ -z "$_f" ] || _j="[\"--on\",\"$_f\"]"
    gc bd update "$3" --set-metadata "gc.dispatch_when_ready=$_t" \
      --set-metadata "gc.dispatch_when_ready_args=$_j" \
      --append-notes "deferred-dispatch: dispatch armed by test at 2026-11-09T12:00:00Z, for $_t on $_f, because $_r. The deferred-dispatch order starts it once nothing holds this bead, and no agent keeps it in context." >/dev/null
    echo "armed $3 for $_t on $_f" ;;
  "bead accept")
    # As the verb does. --dry-run reads, logging no write: the subject's
    # recommendation, where its question stands, whether Accept takes it, and
    # what else holds the subject, an open gate beside the question that no
    # --answering names, as one JSON object; DRY_FAIL fails the read, and
    # DRY_FAIL_LATER fails it once Accept itself has run. Accept itself takes
    # it as ACCEPT_DOES says: by default it closes the question with its answer
    # and clears the recommendation, and refuses a question another answer
    # closed; refuse refuses on its lock; other has another answer reach the
    # question first; taken has the board's Accept take it first, so this one
    # finds no recommendation; stuck answers the question and stops before its
    # clear, leaving the recommendation; asked has an asker record a
    # recommendation for another question, tk-late, before Accept reads it. A
    # question named in place of the bead names the bead that waits on it, and
    # Accept refuses a recommendation that answers another question.
    printf '%s\n' "${GCTK_SCRIPTS_DIR:-unset}" >> "$ST/accept-scripts-dir"
    _s="$3"; _q=""; _dry=""; _ans=" "; _p=""
    if [ "$(gc --harness-read field "$_s" issue_type)" = gate ]; then
      _q="$_s"; _s=$(gc --harness-read onto "$_q" blocks)
    fi
    for x in "$@"; do
      [ "$x" = --dry-run ] && _dry=1
      [ "$_p" = --answering ] && _ans="$_ans$x "
      _p="$x"
    done
    if [ -z "$_dry" ] && [ "${ACCEPT_DOES:-}" = asked ]; then
      gc --harness-write set "$_s" 'metadata.gc.recommendation={"sentence":"answer the late question","gate":"tk-late"}'
    fi
    _rec=$(gc --harness-read meta "$_s" gc.recommendation); [ "$_rec" != "<absent>" ] || _rec=""
    _g=$(printf '%s' "$_rec" | jq -r '.gate // ""' 2>/dev/null)
    _f=$(printf '%s' "$_rec" | jq -r '.formula // ""' 2>/dev/null)
    _sen=$(printf '%s' "$_rec" | jq -r '.sentence // ""' 2>/dev/null)
    if [ -n "$_dry" ]; then
      printf 'read %s\n' "$*" >> "$ST/accept-reads"
      [ -z "${DRY_FAIL:-}" ] || { echo "gctk bead accept: could not read $_s: the store did not answer" >&2; exit 4; }
      [ -z "${DRY_FAIL_LATER:-}" ] || ! grep -q '^gctk bead accept' "$CALLS" 2>/dev/null \
        || { echo "gctk bead accept: could not read $_s: the store did not answer" >&2; exit 4; }
      if [ -z "$_rec" ]; then
        jq -nc --arg b "$_s" '{bead: $b, recommendation: null, holding: [], takes: false, refused: ($b + " carries no recommendation")}'
        exit 0
      fi
      _hold=()
      for g in $(gc --harness-read edges "$_s" blocks); do
        [ "$g" != "$_g" ] || continue
        case "$_ans" in *" $g "*) continue ;; esac
        [ "$(gc --harness-read status "$g")" = closed ] || _hold+=("$g")
      done
      _takes=true; _why=""; _q=open
      if [ "$(gc --harness-read status "$_g")" = closed ]; then
        case "$(gc --harness-read field "$_g" close_reason)" in
          "ruled: accepted: "*) _q=accepted ;;
          *) _q=answered; _takes=false; _why="its question $_g was answered" ;;
        esac
      elif [ -n "$_f" ] && [ "${#_hold[@]}" -gt 0 ]; then
        _takes=false; _why="$_s still waits on ${_hold[*]}, and $_f starts only once nothing but its question holds it"
      fi
      jq -nc --arg b "$_s" --argjson r "$_rec" --arg q "$_q" --argjson t "$_takes" --arg w "$_why" --arg h "${_hold[*]:-}" \
        '{bead: $b, recommendation: $r, question: $q, holding: ($h | split(" ") | map(select(. != ""))), takes: $t} + (if $w == "" then {} else {refused: $w} end)'
      exit 0
    fi
    printf 'gctk %s\n' "$*" >> "$CALLS"
    _answer="ruled: accepted: $_sen accept:0123456789abcdef"
    if [ -n "$_q" ] && [ -n "$_g" ] && [ "$_g" != "$_q" ]; then
      echo "gctk bead accept: its recommendation answers the question $_g, not $_q, which the call names, so Accept does not take $_s's recommendation, since a yes to one question is no yes to another. Nothing started" >&2; exit 4
    fi
    if [ -n "$_g" ] && [ "$(gc --harness-read status "$_g")" = closed ]; then
      case "$(gc --harness-read field "$_g" close_reason)" in
        "ruled: accepted: "*) ;;
        *) echo "gctk bead accept: its question $_g was answered, and that answer stands, so Accept does not take $_s's recommendation. Nothing started" >&2; exit 4 ;;
      esac
    fi
    case "${ACCEPT_DOES:-take}" in
      refuse) echo "gctk bead accept: another Accept on $_s holds its acceptance lock (pid 7), so this one refuses and writes nothing." >&2; exit 4 ;;
      other)  gc --harness-write set "$_g" status=closed "close_reason=moot: the asker withdrew its question"
              echo "gctk bead accept: another answer reached $_s's question $_g first" >&2; exit 4 ;;
      taken)  gc --harness-write set "$_g" status=closed "close_reason=$_answer"
              gc --harness-write unset "$_s" metadata.gc.recommendation
              echo "gctk bead accept: $_s carries no recommendation, so it is a question to discuss. Nothing started." >&2; exit 2 ;;
      stuck)  gc --harness-write set "$_g" status=closed "close_reason=$_answer"
              echo "gctk bead accept: started $_f at $_s (acceptance 0123456789abcdef), but the write that lifts its hold:mayor did not land. The next Accept finishes the lift and the clear without a second start: gctk bead accept $_g" >&2; exit 4 ;;
      *) [ -n "$_rec" ] || { echo "gctk bead accept: $_s carries no recommendation, so it is a question to discuss. Nothing started." >&2; exit 2; }
         gc --harness-write set "$_g" status=closed "close_reason=$_answer"
         gc --harness-write unset "$_s" metadata.gc.recommendation
         echo "gctk bead accept: answered $_g with the operator's yes to $_s's recommendation (acceptance 0123456789abcdef): $_sen.${_f:+ Started $_f}" ;;
    esac ;;
  "gate create")
    # As the verb does: finds the open gate of the type that the --blocks bead
    # waits on for the --await-id bead and files none, or files one with the
    # conversation's edge onto it and prints its id, tk-gate<n> in the
    # conversation's store. It refuses a conversation not assigned to the
    # caller's alias, and GATE_REFUSE refuses with that reason, both writing
    # nothing and exiting 2, as GATE_FAIL fails a write, exiting 4.
    printf 'gctk %s\n' "$*" >> "$CALLS"
    _t=""; _w=""; _b=""; _p=""
    for x in "$@"; do
      [ "$_p" = --type ] && _t="$x"; [ "$_p" = --await-id ] && _w="$x"; [ "$_p" = --blocks ] && _b="$x"
      _p="$x"
    done
    [ "$(gc --harness-read assignee "$_b")" = "${GC_ALIAS:-}" ] \
      || { echo "gctk gate create: $_b is assigned to $(gc --harness-read assignee "$_b"), not to the caller's alias \"${GC_ALIAS:-}\". Nothing was written" >&2; exit 2; }
    [ -z "${GATE_REFUSE:-}" ] || { echo "gctk gate create: $GATE_REFUSE. Nothing was written" >&2; exit 2; }
    [ -z "${GATE_FAIL:-}" ] || { echo "gctk gate create: ledger: the $_t gate on $_w for $_b did not file: simulated" >&2; exit 4; }
    for g in $(gc --harness-read edges "$_b" blocks); do
      if [ "$(gc --harness-read field "$g" await_type)" = "$_t" ] && [ "$(gc --harness-read field "$g" await_id)" = "$_w" ] \
         && [ "$(gc --harness-read status "$g")" != closed ]; then
        echo "gctk gate create: $_b already waits on the open gate $g for $_w; no second gate filed" >&2
        echo "$g"; exit 0
      fi
    done
    _n=$(( $(cat "$ST/gates" 2>/dev/null || echo 0) + 1 )); echo "$_n" > "$ST/gates"
    _g="${_b%%-*}-gate$_n"
    gc --harness-write row "$_g" "title=Back when $_w's PR needs your review, or once $_w closes" issue_type=gate status=open assignee= \
      'metadata:={}' "await_type=$_t" "await_id=$_w"
    printf '%s|blocks|%s\n' "$_g" "$_b" >> "$STUB_DEPS"
    echo "gctk gate create: filed $_g, which holds $_b until $_w's PR reads needs-review or merging in its own right, or $_w closes" >&2
    echo "$_g" ;;
  *) printf 'gctk %s\n' "$*" >> "$CALLS"; echo "gctk fake: unsupported '$*'" >&2; exit 2 ;;
esac
GCTK

# --- timeout stub -------------------------------------------------------------
# Runs what it is given, so a suite never waits on a real bound, and logs its
# arguments to $ST/timeout-args. GCTK_STALL stands for a status read that never
# answers, as GH_STALL=<text> stands for a connection that
# never answers the gh call whose arguments hold <text>: under the bound it runs
# out of time, as timeout reports it, and with no bound it answers as usual, which
# is how (APPROVE-STALL) tells the two apart.
{ _stub_shebang; cat; } > "$BIN/timeout" <<'T'
printf '%s\n' "$*" >> "$ST/timeout-args"
while :; do
  case "${1:-}" in
    --foreground) shift ;;
    -k) shift 2 ;;
    *) break ;;
  esac
done
shift
if [ "${1:-}" = gh ] && [ -n "${GH_STALL:-}" ]; then
  case "$*" in *"$GH_STALL"*) exit 124 ;; esac
fi
[ -n "${GCTK_STALL:-}" ] && [ "${1:-}" = "${GCTK_BIN:-}" ] && exit 124
exec "$@"
T
chmod +x "$BIN/gh" "$BIN/gctk" "$BIN/timeout"

# --- the hooks a case lands another writer's change through --------------------
# Each runs before the fake answers the call STUB_HOOK_AT names (the fake's
# doc.go), and writes the store through the fixture writers, which log nothing.
# earlier-answer closes the gate a resolve names with EARLIER_ANSWER as its
# reason, an answer that reached the gate inside the resolve call, before the
# sign-off's own. before-update changes the conversation between the sign-off's
# read and its write: STEAL_BEFORE_UPDATE gives it to another sitting,
# DISMISS_BEFORE_UPDATE closes it as a dismiss does, keeping its holder, and
# RETURN_BEFORE_UPDATE puts it back in the operator's queue. second-fails lets
# the first call it hooks through and fails each one after it, and
# list-id-fails fails a listing whose --id names LIST_DOWN_ID.
{ _stub_shebang; cat; } > "$TMP/earlier-answer" <<'E'
gc --harness-write set "$4" status=closed "close_reason=$EARLIER_ANSWER"
E
{ _stub_shebang; cat; } > "$TMP/before-update" <<'U'
if [ -n "${STEAL_BEFORE_UPDATE:-}" ]; then gc --harness-write set "$3" assignee=gc-toolkit/gc-toolkit.c-tk-conv; fi
if [ -n "${DISMISS_BEFORE_UPDATE:-}" ]; then gc --harness-write set "$3" status=closed "close_reason=dismissed by the operator"; fi
if [ -n "${RETURN_BEFORE_UPDATE:-}" ]; then gc --harness-write set "$3" assignee=human status=open; fi
exit 0
U
{ _stub_shebang; cat; } > "$TMP/second-fails" <<'F'
[ -e "$ST/hooked" ] && { echo "bd show: data plane down" >&2; exit 1; }
: > "$ST/hooked"
F
{ _stub_shebang; cat; } > "$TMP/list-id-fails" <<'L'
_p=""
for a in "$@"; do
  if [ "$_p" = --id ]; then
    case ",$a," in *",$LIST_DOWN_ID,"*) echo "bd list: data plane down" >&2; exit 1 ;; esac
  fi
  _p="$a"
done
exit 0
L
chmod +x "$TMP/earlier-answer" "$TMP/before-update" "$TMP/second-fails" "$TMP/list-id-fails"

# --- stub pack scripts at the rig root the sign-off searches first ------------
S="$TMP/rig/assets/scripts"
# The rework and the retirement stand-ins each log the rig they ran in: GC_RIG,
# GC_RIG_ROOT and the working directory. The rework names the ask it filed,
# tk-child, or REWORK_CHILD, and files it in the store as `gctk review ask`
# does: a task naming the conversation as its source through a discovered-from
# edge, and waiting on each --waiting-on bead by its own blocks edge, onto the
# id trimmed as gctk review ask trims it. An ask the store holds already is the
# one the writer finds by its source and reason, so it files nothing.
# REWORK_NO_CHILD files none, for an ask that does not read.
cat > "$S/converse-rework.sh" <<'R'
#!/usr/bin/env bash
printf 'converse-rework %s\n' "$*" >> "$CALLS"
printf 'converse-rework ran in GC_RIG=%s GC_RIG_ROOT=%s PWD=%s\n' "${GC_RIG:-}" "${GC_RIG_ROOT:-}" "$PWD" >> "$CALLS"
[ -n "${REWORK_FAIL:-}" ] && { echo "rework refused: anchor has no branch"; exit 2; }
_child="${REWORK_CHILD:-tk-child}"
_r=""; _p=""; for x in "$@"; do [ "$_p" = "--ruling-bead" ] && _r="$x"; _p="$x"; done
_held=$(gc --harness-read status "$_child")
if [ -z "${REWORK_NO_CHILD:-}" ] && [ "$_held" = "<absent>" ]; then
  gc --harness-write row "$_child" "title=Review ask: the ruling" issue_type=task status=open assignee= 'metadata:={"branch":"polecat/anc"}'
  printf '%s|discovered-from|%s\n' "$_child" "$_r" >> "$STUB_DEPS"
  _p=""; for x in "$@"; do
    [ "$_p" = "--waiting-on" ] && printf '%s|blocks|%s\n' "$(jq -rn --arg w "$x" '$w | gsub("^\\s+|\\s+$"; "")')" "$_child" >> "$STUB_DEPS"
    _p="$x"
  done
fi
echo "$_child ask filed"
R
# RETIRE_FAIL models pr-dispose.sh recording the disposition and then failing
# to close the PR, which leaves it open.
cat > "$S/pr-dispose.sh" <<'D'
#!/usr/bin/env bash
printf 'pr-dispose %s\n' "$*" >> "$CALLS"
printf 'pr-dispose ran in GC_RIG=%s GC_RIG_ROOT=%s PWD=%s\n' "${GC_RIG:-}" "${GC_RIG_ROOT:-}" "$PWD" >> "$CALLS"
_a=""; _k=""; _p=""; for a in "$@"; do [ "$_p" = "--anchor" ] && _a="$a"; [ "$_p" = "--kind" ] && _k="$a"; _p="$a"; done
gc bd update "$_a" --set-metadata "gc.pr_close_disposition_kind=$_k" >/dev/null
[ -n "${RETIRE_FAIL:-}" ] && { echo "pr-dispose: the marker is recorded but 'gh pr close 7' failed and the PR is still OPEN"; exit 1; }
echo "pr-dispose: closed PR#7 as $_k"
D
cat > "$S/pr-sitting-comment.sh" <<'P'
#!/usr/bin/env bash
printf 'pr-sitting-comment %s\n' "$*" >> "$CALLS"
P
chmod +x "$S"/*.sh
# Linked after the chmod, which would otherwise follow each link and change the
# mode of the pack's own file.
for _lib in converse-signoff.sh conversation.sh work-outcome.sh bd-lib.sh bead-store.sh rig-map.sh dispatch-path.sh resolve-route.sh; do
    ln -s "$HERE/$_lib" "$S/$_lib"
done
SCRIPT="$S/converse-signoff.sh"

mkdir -p "$TMP/rig-a" "$TMP/rig-b" "$TMP/city"
RIG_A="$(cd "$TMP/rig-a" && pwd -P)"; RIG_B="$(cd "$TMP/rig-b" && pwd -P)"; CITY_ROOT="$(cd "$TMP/city" && pwd -P)"
STUB_RIGS="$TMP/rigs.json"
printf '{"rigs":[{"name":"the-city","prefix":"hq","path":"%s","hq":true},{"name":"rig-a","prefix":"tk","path":"%s","hq":false},{"name":"rig-b","prefix":"rb","path":"%s","hq":false}]}\n' \
    "$CITY_ROOT" "$RIG_A" "$RIG_B" > "$STUB_RIGS"
STUB_AGENTS="$TMP/agents.json"
printf '{"agents":[{"qualified_name":"rig-a/gc-toolkit.polecat"},{"qualified_name":"rig-b/gc-toolkit.polecat"},{"qualified_name":"gc-toolkit.mechanik"}]}\n' > "$STUB_AGENTS"
GH_CALLS="$TMP/gh-calls" GCTK_CALLS="$TMP/gctk-calls" GCTK_BIN="$BIN/gctk" GC_RIG_ROOT="$TMP/rig"
export STUB_RIGS STUB_AGENTS GH_CALLS GCTK_CALLS GCTK_BIN GC_RIG_ROOT RIG_A RIG_B CITY_ROOT

# --- fixtures -----------------------------------------------------------------
# A bead's edge is a dep row: `edge <id> <type> <on>` is <id>'s edge onto <on>.
fresh() {
    store '[]'; : > "$STUB_DEPS"; echo '[]' > "$STUB_COMMENTS"
    : > "$CALLS"; : > "$GH_CALLS"; : > "$GCTK_CALLS"; rm -rf "$ST"; mkdir -p "$ST"
}
# bead <id> [type] [status] [assignee]
bead() { brow "$1" "title=the bead $1" "issue_type=${2:-task}" "status=${3:-open}" "assignee=${4:-}" 'metadata:={}'; }
# gate <id> <key> — an open human gate.
gate() { brow "$1" "title=the bead $1" issue_type=gate status=open assignee= 'metadata:={}' await_type=human "await_id=$2"; }
edge() {
    if [ "$2" = blocks ]; then printf '%s|blocks|%s\n' "$3" "$1" >> "$STUB_DEPS"
    else printf '%s|%s|%s\n' "$1" "$2" "$3" >> "$STUB_DEPS"; fi
}
setf() { bset "$1" "$2=$3"; }
setm() { bset "$1" "metadata.$2=$3"; }
field() { local v; v=$(bfield "$1" "$2"); [ "$v" = "<absent>" ] || printf '%s' "$v"; }
# acts <id> — the bead's comments, which on a conversation are its actions.
acts() { local a; a=$(bcomments "$1"); printf '%s' "${a//$'\n'/|}"; }
# meta <id> <key> — a metadata value, empty when the bead carries none.
meta() { local v; v=$("$HARNESS_FAKE_GC" --harness-read meta "$1" "$2"); [ "$v" = "<absent>" ] || printf '%s' "$v"; }
# headline is the line under the last takeaway heading in the bead's notes,
# empty when it carries none.
headline() { field "$1" notes | awk '/^## Takeaway \(/ { getline h } END { print h }'; }
# calls — the lines of the call log that write, in order, and nth_write <n> the
# n-th of them.
calls() { grep -E "$WRITES" "$CALLS" || true; }
# untimed — the write lines with the time a `## Ruled` heading carries masked,
# so the writes of two runs compare equal.
untimed() { sed -E 's/## Ruled \([^,]*, conversation /## Ruled (<time>, conversation /'; }
nth_write() {
    local c i=1
    c=$(calls)
    while [ "$i" -lt "$1" ]; do c=${c#*$'\n'}; i=$((i + 1)); done
    printf '%s' "${c%%$'\n'*}"
}
# conv <id> <subject> [assignee] — a conversation a sitting holds.
conv() { bead "$1" task in_progress "${3:-gc-toolkit/gc-toolkit.$1}"; edge "$1" tracks "$2"; }
# The acceptance case's anchor: a recommendation's gate and a review gate, and
# the conversation that took up the review gate alone.
acceptance() {
    fresh; bead tk-anc
    gate tk-rec first-reaction; edge tk-anc blocks tk-rec
    gate tk-rev review-needs-you.tk-find; edge tk-anc blocks tk-rev
    conv tk-conv tk-anc; edge tk-conv replies-to tk-rev
}
# An open PR whose merge only the conversation's own gate holds, so resolving
# that gate releases the merge.
open_pr() {
    fresh; bead tk-anc; setm tk-anc merge_result pull_request_pending
    gate tk-rev conversation; edge tk-anc blocks tk-rev
    conv tk-conv tk-anc; edge tk-conv replies-to tk-rev
}

# run_signoff <args...> -> RC, OUT (stdout and stderr), from a cwd outside any
# checkout.
run_signoff() {
    set +e
    OUT="$(cd "$TMP/cwd" && bash "$SCRIPT" "$@" 2>&1)"; RC=$?
    set -e
}
writes() { grep -c -E "$WRITES" "$CALLS" || true; }
# merge_held <bead> — "held" while the real finalize gate refuses the bead, as it
# does while an open human gate holds it.
merge_held() {
    if (cd "$TMP/cwd" && bash "$HERE/finalize-gate.sh" check "$1" >/dev/null 2>&1); then echo released; else echo held; fi
}
# consequence <ruling> — the record gc.ruling_consequence keeps for the ruling
# on tk-conv, a flat object, as the sign-off writes it.
consequence() { local m r; m=$(meta tk-conv gc.ruling_consequence); r=${m#*\""$1"\":\{}; [ "$r" = "$m" ] || printf '{%s}' "${r%%\}*}"; }
RULED=(--ruled yes --ruling "fix the retry before the merge" --no-wait)
RETIRED=(--ruled yes --ruling "the work moved to the new design" --no-wait)
ANSWERED=(--ruling "fix the retry before the merge" --outcome "ruled on the review; the rollout is still open")

echo "# refusals before any write"
acceptance; run_signoff --outcome x
eq "$RC" 2 "(USAGE) a missing --conversation exits 2"
run_signoff --conversation tk-conv
eq "$RC" 2 "(USAGE) a missing --outcome exits 2"
run_signoff --conversation tk-conv --outcome x --ruled yes
eq "$RC" 2 "(USAGE) --ruled yes without --ruling exits 2"
run_signoff --conversation tk-conv --outcome x --rework
eq "$RC" 2 "(USAGE) --rework without a ruling exits 2"
run_signoff --conversation tk-conv --outcome x --leave tk-rev
eq "$RC" 2 "(USAGE) --leave without a ruling exits 2"
run_signoff --conversation tk-conv --outcome x "${RULED[@]}" --no-rework --pr-anchor tk-anc
eq "$RC" 2 "(USAGE) --pr-anchor without --rework or --retire exits 2"
run_signoff --conversation tk-conv --outcome x "${RULED[@]}" --leave tk-rec
eq "$RC" 2 "(USAGE) --leave on a gate the conversation does not reply to exits 2"
eq "$(writes)" 0 "(USAGE) …and nothing is written"
acceptance; run_signoff --conversation tk-anc --outcome x "${RULED[@]}"
eq "$RC" 2 "(NOT-CONV) a bead that is no conversation exits 2"
eq "$(writes)" 0 "(NOT-CONV) …writing nothing"
acceptance; STUB_LIST_FAIL=1 run_signoff --conversation tk-conv --outcome x "${RULED[@]}"
eq "$RC" 1 "(UNREAD) a conversation that does not read stops the sign-off"
has "$OUT" "NOT SIGNED OFF" "(UNREAD) …saying not to post the sign-off"
eq "$(writes)" 0 "(UNREAD) …and writes nothing"
acceptance; run_signoff --conversation tk-conv --subject tk-rec --outcome x "${RULED[@]}"
eq "$RC" 2 "(SUBJECT) a --subject other than the bead the conversation tracks exits 2"

echo "# the acceptance case: the sign-off resolves only the gate its conversation replies to"
acceptance
run_signoff --conversation tk-conv --outcome "review settled: fix the retry first" "${RULED[@]}"
eq "$RC" 0 "(ONLY-REPLIED) the sign-off exits 0"
eq "$(field tk-rev status)/$(field tk-rev close_reason)" "closed/ruled: fix the retry before the merge" "(ONLY-REPLIED) the review gate it replies to is resolved with ruled: <ruling>"
eq "$(field tk-rec status)" "open" "(ONLY-REPLIED) the recommendation's gate, which it does not reply to, stays open"
hasnt "$(calls)" "gate resolve tk-rec" "(ONLY-REPLIED) …and is never resolved"
eq "$(headline tk-anc)" "review settled: fix the retry first" "(ONLY-REPLIED) the subject carries the headline"
eq "$(field tk-conv status)" "closed" "(ONLY-REPLIED) the conversation is closed"
eq "$(field tk-conv close_reason)" "review settled: fix the retry first" "(ONLY-REPLIED) …with the headline as its close reason"
eq "$(meta tk-conv gc.work_outcome)" "no-op" "(ONLY-REPLIED) …and gc.work_outcome=no-op stamped before the close"
has "$OUT" "resolved gate tk-rev" "(ONLY-REPLIED) the resolve is reported"
has "$OUT" "it held tk-anc" "(ONLY-REPLIED) …with the bead it released"
eq "$(acts tk-conv)" "Ruled: fix the retry before the merge" "(ONLY-REPLIED) the ruling, the answer the gate now carries, is the one action recorded on the conversation"
eq "$(grep '^pr-sitting-comment' "$CALLS")" "pr-sitting-comment refresh --sitting tk-conv" "(ONLY-REPLIED) the visit's comment on the PR is drawn again from the conversation, with no text of the sign-off's own"
case "$(calls)" in
  *"gctk bead takeaway"*"gate resolve tk-rev"*"bd comment tk-conv Ruled: "*"bd close tk-conv"*"pr-sitting-comment refresh"*) ok "(ORDER) headline, then the gate and the ruling it carries, then the close, then the comment drawn again" ;;
  *) bad "(ORDER) the writes ran out of order: $(calls)" ;;
esac
acceptance
run_signoff --conversation tk-conv --outcome "ruled — fix the retry first" "${RULED[@]}"
eq "$(headline tk-anc)" "ruled — fix the retry first" "(LABEL) the headline keeps the label the settle skill's form opens it with"
hasnt "$(acts tk-conv)" "fix the retry first" "(LABEL) …and the headline, the subject's, is none of the visit's actions"
SIGNED="$(calls)"
run_signoff --conversation tk-conv --outcome "review settled: fix the retry first" "${RULED[@]}"
eq "$RC" 0 "(RERUN) a re-run of a finished sign-off exits 0"
has "$OUT" "gate tk-rev was already cleared before this sign-off" "(RERUN) …finding its gate already answered"
eq "$(grep -c '^bd close' "$CALLS")" "$(printf '%s\n' "$SIGNED" | grep -c '^bd close')" "(RERUN) …and closing nothing again"
eq "$(acts tk-conv)" "Ruled: fix the retry before the merge" "(RERUN) …and recording its ruling no second time"

echo "# the ruling goes into the subject's notes, where a worker's opening read finds it"
# ruled_blocks <id> — how many `## Ruled (` headings the bead's notes carry.
ruled_blocks() { field "$1" notes | grep -c '^## Ruled (' || true; }
acceptance
run_signoff --conversation tk-conv --outcome "review settled: fix the retry first" "${RULED[@]}"
eq "$RC" 0 "(RULED-NOTE) the sign-off exits 0"
has "$(field tk-anc notes)" ", conversation tk-conv)
fix the retry before the merge" "(RULED-NOTE) the subject's notes carry the ruling under a heading that names the conversation"
eq "$(ruled_blocks tk-anc)" 1 "(RULED-NOTE) …once"
has "$(calls)" "gctk bead note tk-anc ## Ruled (" "(RULED-NOTE) …through gctk bead note, which writes in the store gc routes the subject to"
case "$(calls)" in
  *"gctk bead takeaway tk-anc"*"## Ruled ("*"gate resolve tk-rev"*"bd close tk-conv"*) ok "(RULED-NOTE-ORDER) the headline, then the ruling's note, then the gate and the close" ;;
  *) bad "(RULED-NOTE-ORDER) the writes ran out of order: $(calls)" ;;
esac
run_signoff --conversation tk-conv --outcome "review settled: fix the retry first" "${RULED[@]}"
eq "$RC" 0 "(RULED-NOTE-RERUN) a re-run of the same ruling exits 0"
eq "$(ruled_blocks tk-anc)" 1 "(RULED-NOTE-RERUN) …writing the ruling's note no second time"
has "$OUT" "tk-anc's notes already carry this ruling under conversation tk-conv" "(RULED-NOTE-RERUN) …and saying so"
setf tk-anc notes "$(field tk-anc notes)
Accept started mol-fix (acceptance 0123456789abcdef); the recommendation is cleared."
run_signoff --conversation tk-conv --outcome "review settled: fix the retry first" "${RULED[@]}"
eq "$(ruled_blocks tk-anc)" 1 "(RULED-NOTE-LATER) a note appended after the ruling's block, such as an Accept's, leaves a re-run writing the ruling no second time"
acceptance
setf tk-anc notes "## Ruled (2026-11-01T09:00:00Z, conversation tk-other)
fix the retry before the merge
## Ruled (2026-11-02T09:00:00Z, conversation tk-conv)
ship it as it stands"
run_signoff --conversation tk-conv --outcome "review settled: fix the retry first" "${RULED[@]}"
eq "$(ruled_blocks tk-anc)" 3 "(RULED-NOTE-OTHER) the same words under another conversation, or another ruling under this one, do not count, so the note is written"
acceptance
run_signoff --conversation tk-conv --answer tk-rev "${ANSWERED[@]}"
eq "$RC" 0 "(RULED-NOTE-ANSWER) an answer on a turn that does not sign off exits 0"
has "$(field tk-anc notes)" ", conversation tk-conv)
fix the retry before the merge" "(RULED-NOTE-ANSWER) …and writes the ruling into the subject's notes too"
acceptance
run_signoff --conversation tk-conv --outcome "review settled" --ruled yes --ruling "ruled: keep the retry" --no-wait
has "$(field tk-anc notes)" ", conversation tk-conv)
keep the retry" "(RULED-NOTE-PREFIX) a ruling given with its ruled: prefix is written as the gates carry it after that prefix"
acceptance
STUB_UPDATE_FAIL_ON='## Ruled' run_signoff --conversation tk-conv --outcome "review settled: fix the retry first" "${RULED[@]}"
eq "$RC" 1 "(RULED-NOTE-REFUSED) a ruling's note the store refuses stops the sign-off"
has "$OUT" "gctk bead note did not land the ruling on tk-anc's notes" "(RULED-NOTE-REFUSED) …saying so"
has "$OUT" "gctk bead note: the note did not land on tk-anc's notes" "(RULED-NOTE-REFUSED) …beneath the note verb's own message"
eq "$(field tk-rev status)/$(field tk-conv status)" "open/in_progress" "(RULED-NOTE-REFUSED) …with the gate still open and the conversation not closed"
acceptance
run_signoff --conversation tk-conv --outcome "review settled: fix the retry first" --ruled no
eq "$RC" 0 "(RULED-NOTE-NO) a cut-short sign-off exits 0"
eq "$(ruled_blocks tk-anc)" 0 "(RULED-NOTE-NO) …and writes no ruling into the subject's notes"
fresh; bead hq-sub; gate hq-g conversation; edge hq-sub blocks hq-g
conv tk-conv hq-sub; edge tk-conv replies-to hq-g
run_signoff --conversation tk-conv --outcome "settled" "${RULED[@]}"
eq "$RC" 0 "(RULED-NOTE-CITY) a ruling on a subject in the city's own store exits 0"
has "$(field hq-sub notes)" ", conversation tk-conv)
fix the retry before the merge" "(RULED-NOTE-CITY) …and writes the ruling into that subject's notes"

echo "# an answer that reached the gate first stands"
acceptance; edge tk-conv replies-to tk-rec; bset tk-rec status=closed "close_reason=ruled: accepted mol-fix accept:0123456789abcdef"
run_signoff --conversation tk-conv --outcome "settled" "${RULED[@]}"
eq "$RC" 0 "(ALREADY) a gate Accept cleared before the sign-off does not stop it"
has "$OUT" 'gate tk-rec was already cleared before this sign-off: "ruled: accepted mol-fix accept:0123456789abcdef"' "(ALREADY) …which reports the gate was already cleared"
eq "$(field tk-rec close_reason)" "ruled: accepted mol-fix accept:0123456789abcdef" "(ALREADY) …and the gate keeps Accept's answer"
acceptance; STUB_HOOK_AT="gate resolve" STUB_HOOK="$TMP/earlier-answer" EARLIER_ANSWER="moot: the finding was withdrawn" run_signoff --conversation tk-conv --outcome "settled" "${RULED[@]}"
eq "$RC" 0 "(EARLIER) an answer that reaches the gate inside the sign-off's resolve exits 0"
has "$OUT" 'another answer reached gate tk-rev first: "moot: the finding was withdrawn"' "(EARLIER) …reporting that answer"
eq "$(field tk-rev close_reason)" "moot: the finding was withdrawn" "(EARLIER) …which stands"

echo "# a gate about two beads: one resolve, one record"
fresh; bead tk-anc; bead tk-kid; gate tk-bc bring-current; edge tk-anc blocks tk-bc; edge tk-kid blocks tk-bc
conv tk-conv tk-anc; edge tk-conv replies-to tk-bc
run_signoff --conversation tk-conv --outcome "merge main in, keep the branch" "${RULED[@]}"
eq "$RC" 0 "(SHARED) the sign-off on the anchor's sitting exits 0"
eq "$(field tk-bc status)" "closed" "(SHARED) the gate is resolved once"
has "$OUT" "it held tk-anc tk-kid" "(SHARED) …releasing both beads, read from its blocks dependents"
eq "$(headline tk-anc)" "merge main in, keep the branch" "(SHARED) the headline is on the anchor"
eq "$(headline tk-kid)" "" "(SHARED) …and the child's headline is unchanged"
eq "$(field tk-kid notes)" "" "(SHARED) …as are its notes: it reads the answer in the gate's resolve reason"
hasnt "$(calls)" "update tk-kid" "(SHARED) …the child is never written"

echo "# a member's gate answered from the epic's sitting"
fresh; bead tk-epic epic; bead tk-mem; edge tk-mem parent-child tk-epic; gate tk-mg design-choice; edge tk-mem blocks tk-mg
conv tk-conv tk-epic; edge tk-conv replies-to tk-mg
run_signoff --conversation tk-conv --outcome "the epic takes option B" "${RULED[@]}"
eq "$RC" 0 "(EPIC) the epic's sign-off exits 0"
eq "$(field tk-mg status)" "closed" "(EPIC) the member's gate is resolved"
eq "$(headline tk-epic)" "the epic takes option B" "(EPIC) the record and headline go on the epic"
hasnt "$(calls)" "update tk-mem" "(EPIC) …and the member is never written"

echo "# an open PR a gate releases: a member's PR answered from the epic's sitting"
# The member is an open PR behind its own gate, which only the epic's
# conversation replies to. Answering the gate releases the member's merge, so
# the ruling must say what it does to the member's PR, and the rework or the
# retirement lands on that PR before the gate is resolved. The record and the
# headline stay on the epic.
epic_pr() {
    fresh; bead tk-epic epic; bead tk-mem; setm tk-mem merge_result pull_request_pending; setm tk-mem pr_number 52; edge tk-mem parent-child tk-epic
    gate tk-mg design-choice; edge tk-mem blocks tk-mg
    conv tk-conv tk-epic; edge tk-conv replies-to tk-mg
}
epic_pr
eq "$(merge_held tk-mem)" held "(EPIC-PR) the member's gate holds its open PR's merge before the ruling"
run_signoff --conversation tk-conv --outcome "the epic takes option B" "${RULED[@]}"
eq "$RC" 2 "(EPIC-PR) a ruling whose gate releases a member's open PR, saying nothing of that PR, exits 2"
has "$OUT" "reaches tk-mem, each an open PR" "(EPIC-PR) …naming the member's PR"
eq "$(writes)" 0 "(EPIC-PR) …writing nothing"
eq "$(merge_held tk-mem)" held "(EPIC-PR) …so the gate still holds the member's merge"
run_signoff --conversation tk-conv --outcome "the epic takes option B" "${RULED[@]}" --rework
eq "$RC" 0 "(EPIC-PR-REWORK) --rework exits 0"
has "$(calls)" "converse-rework --anchor tk-mem --ruling-bead tk-conv --ruling fix the retry before the merge" "(EPIC-PR-REWORK) the rework is filed on the member's PR, sourced by the epic's conversation"
hasnt "$(calls)" "converse-rework --anchor tk-epic" "(EPIC-PR-REWORK) …never on the epic"
case "$(calls)" in
  *"converse-rework --anchor tk-mem"*"gate resolve tk-mg"*) ok "(EPIC-PR-REWORK) …before the member's gate is resolved" ;;
  *) bad "(EPIC-PR-REWORK) the gate was resolved before the rework was filed: $(calls)" ;;
esac
eq "$(headline tk-epic)" "the epic takes option B" "(EPIC-PR-REWORK) the record and headline stay on the epic"
eq "$(headline tk-mem)" "" "(EPIC-PR-REWORK) …and the member carries none"
eq "$(acts tk-conv)" "Sent PR #52 back for rework.|Ruled: fix the retry before the merge" "(EPIC-PR-REWORK) the conversation records the member's PR it sent back, then the ruling"
eq "$(grep '^pr-sitting-comment' "$CALLS")" "pr-sitting-comment refresh --sitting tk-conv" "(EPIC-PR-REWORK) …and the visit's comment, on the epic's own PR, is drawn again from the conversation"
epic_pr
run_signoff --conversation tk-conv --outcome "the member's PR moves to the new design" "${RETIRED[@]}" --retire not-needed
eq "$RC" 0 "(EPIC-PR-RETIRE) --retire exits 0"
case "$(calls)" in
  *"pr-dispose --anchor tk-mem --successor tk-conv --kind not-needed"*"gate resolve tk-mg"*) ok "(EPIC-PR-RETIRE) the member's PR is retired before its gate is resolved" ;;
  *) bad "(EPIC-PR-RETIRE) the member's PR was not retired before its gate: $(calls)" ;;
esac
hasnt "$(calls)" "pr-dispose --anchor tk-epic" "(EPIC-PR-RETIRE) …and the epic is never disposed"
epic_pr
run_signoff --conversation tk-conv --outcome "the epic takes option B" "${RULED[@]}" --no-rework
eq "$RC" 0 "(EPIC-PR-NO-REWORK) --no-rework exits 0"
has "$OUT" "the ruling leaves the branch of tk-mem as it stands" "(EPIC-PR-NO-REWORK) the member's branch is said to stand"
eq "$(acts tk-conv)" "Ruled: fix the retry before the merge" "(EPIC-PR-NO-REWORK) …and the ruling is the only action recorded"
hasnt "$(calls)" "converse-rework" "(EPIC-PR-NO-REWORK) …and nothing is filed"
epic_pr
run_signoff --conversation tk-conv --answer tk-mg "${ANSWERED[@]}"
eq "$RC" 2 "(EPIC-PR-ANSWER) an answer on a turn that does not sign off, releasing a member's open PR and saying nothing of it, exits 2"
eq "$(writes)" 0 "(EPIC-PR-ANSWER) …writing nothing"
eq "$(merge_held tk-mem)" held "(EPIC-PR-ANSWER) …so the gate still holds the member's merge"
run_signoff --conversation tk-conv --answer tk-mg "${ANSWERED[@]}" --rework
eq "$RC" 0 "(EPIC-PR-ANSWER) the answer with --rework exits 0"
case "$(calls)" in
  *"converse-rework --anchor tk-mem --ruling-bead tk-conv"*"gate resolve tk-mg"*) ok "(EPIC-PR-ANSWER) the member's rework is filed before its gate is resolved" ;;
  *) bad "(EPIC-PR-ANSWER) the gate was resolved before the member's rework: $(calls)" ;;
esac
eq "$(field tk-conv status)" "in_progress" "(EPIC-PR-ANSWER) the conversation stays open"
# An attempt that files the member's rework and resolves its gate, then stops
# because the conversation's close does not land, asks for a re-run. The gate
# then reads closed with this ruling's answer, and the re-run must still reach
# the member's PR, where the real converse-rework.sh adopts the child the first
# attempt filed, rather than fall back to the epic, which it refuses.
epic_pr; STUB_CLOSE_FAIL=tk-conv run_signoff --conversation tk-conv --outcome "the epic takes option B" "${RULED[@]}" --rework
eq "$RC" 1 "(EPIC-PR-RERUN) a sign-off whose close does not land stops short"
eq "$(field tk-mg status)" "closed" "(EPIC-PR-RERUN) …after resolving the member's gate"
: > "$CALLS"
run_signoff --conversation tk-conv --outcome "the epic takes option B" "${RULED[@]}" --rework
eq "$RC" 0 "(EPIC-PR-RERUN) the re-run exits 0"
has "$(calls)" "converse-rework --anchor tk-mem --ruling-bead tk-conv" "(EPIC-PR-RERUN) …sending the rework to the member's PR again"
hasnt "$(calls)" "converse-rework --anchor tk-epic" "(EPIC-PR-RERUN) …never to the epic"
eq "$(field tk-conv status)" "closed" "(EPIC-PR-RERUN) …and closes the conversation"
# A re-run that says nothing of the PR still reaches it through the gate this
# ruling's answer closed, so it is asked what the ruling does to that PR.
epic_pr; STUB_CLOSE_FAIL=tk-conv run_signoff --conversation tk-conv --outcome "the epic takes option B" "${RULED[@]}" --rework
run_signoff --conversation tk-conv --outcome "the epic takes option B" "${RULED[@]}"
eq "$RC" 2 "(EPIC-PR-RERUN) a re-run saying nothing of the PR exits 2"
has "$OUT" "reaches tk-mem, each an open PR" "(EPIC-PR-RERUN) …naming the member's PR"
# What a ruling reaches is what it releases. A gate another answer closed first
# has already released its beads, and a reply onto a bead that is no human gate
# resolves nothing, in any status and under any close reason.
epic_pr; setf tk-mg status closed; setf tk-mg close_reason "moot: the question was withdrawn"
run_signoff --conversation tk-conv --outcome "the epic takes option B" "${RULED[@]}"
eq "$RC" 0 "(EPIC-PR-EARLIER) a gate another answer closed first does not reach the PR behind it"
has "$OUT" "gate tk-mg was already cleared before this sign-off" "(EPIC-PR-EARLIER) …and that answer stands"
# reply_to_task -> a member's open PR behind a task the epic's conversation replies to.
reply_to_task() {
    fresh; bead tk-epic epic; bead tk-mem; setm tk-mem merge_result pull_request_pending; edge tk-mem parent-child tk-epic
    bead tk-note; edge tk-mem blocks tk-note
    conv tk-conv tk-epic; edge tk-conv replies-to tk-note
}
reply_to_task
run_signoff --conversation tk-conv --outcome "the epic takes option B" "${RULED[@]}"
eq "$RC" 0 "(EPIC-PR-NO-GATE) an open reply target that is no human gate does not reach the PR behind it"
has "$OUT" "tk-note, which conversation tk-conv replies to, is no human gate" "(EPIC-PR-NO-GATE) …and it resolves nothing"
reply_to_task; setf tk-note status closed; setf tk-note close_reason "ruled: fix the retry before the merge"
run_signoff --conversation tk-conv --outcome "the epic takes option B" "${RULED[@]}"
eq "$RC" 0 "(EPIC-PR-NO-GATE) a closed one under this ruling's own answer does not reach it either"
# Each reply target is judged by its own row, so a human gate the conversation
# also answers lends the task beside it nothing.
reply_to_task; bead tk-other; gate tk-rg approach; edge tk-other blocks tk-rg; edge tk-conv replies-to tk-rg
run_signoff --conversation tk-conv --outcome "the epic takes option B" "${RULED[@]}"
eq "$RC" 0 "(EPIC-PR-NO-GATE) a human gate answered beside that reply target does not make it reach the PR"
has "$OUT" "tk-note, which conversation tk-conv replies to, is no human gate" "(EPIC-PR-NO-GATE) …it still resolves nothing"
eq "$(field tk-rg status)" "closed" "(EPIC-PR-NO-GATE) …and the gate beside it is answered"

echo "# a gate about the subject and another open PR"
# One gate blocks the subject's PR and another PR, so its answer releases both.
# A conversation files one live rework, so --rework or --retire names the PR it
# acts on, and the other stands under the ruling.
shared_pr() {
    fresh; bead tk-anc; setm tk-anc merge_result pull_request_pending; bead tk-pr2; setm tk-pr2 merge_result pull_request_pending
    gate tk-sg approach; edge tk-anc blocks tk-sg; edge tk-pr2 blocks tk-sg
    conv tk-conv tk-anc; edge tk-conv replies-to tk-sg
}
shared_pr
run_signoff --conversation tk-conv --outcome "settled" "${RULED[@]}" --rework
eq "$RC" 2 "(SHARED-PR) --rework on a ruling that releases two open PRs, naming neither, exits 2"
has "$OUT" "reaches more than one open PR (tk-anc tk-pr2)" "(SHARED-PR) …naming both"
eq "$(writes)" 0 "(SHARED-PR) …writing nothing"
eq "$(merge_held tk-pr2)" held "(SHARED-PR) …so the gate still holds the other PR's merge"
run_signoff --conversation tk-conv --outcome "settled" "${RULED[@]}" --rework --pr-anchor tk-other
eq "$RC" 2 "(SHARED-PR) --pr-anchor naming no open PR the ruling reaches exits 2"
eq "$(writes)" 0 "(SHARED-PR) …writing nothing"
run_signoff --conversation tk-conv --outcome "the approach stands; fix the retry" "${RULED[@]}" --rework --pr-anchor tk-anc
eq "$RC" 0 "(SHARED-PR) --rework --pr-anchor naming the subject's PR exits 0"
has "$(calls)" "converse-rework --anchor tk-anc --ruling-bead tk-conv" "(SHARED-PR) the rework is filed on the PR it names"
hasnt "$(calls)" "converse-rework --anchor tk-pr2" "(SHARED-PR) …and on no other"
case "$(calls)" in
  *"converse-rework --anchor tk-anc"*"gate resolve tk-sg"*) ok "(SHARED-PR) …before the shared gate is resolved" ;;
  *) bad "(SHARED-PR) the shared gate was resolved before the rework: $(calls)" ;;
esac
has "$OUT" "the ruling leaves the branch of tk-pr2 as it stands" "(SHARED-PR) the other PR stands under the ruling"
eq "$(acts tk-conv)" "Sent the PR of tk-anc back for rework.|Ruled: fix the retry before the merge" "(SHARED-PR) the conversation records the PR it sent back, named by its anchor where it records no number, then the ruling"
eq "$(headline tk-pr2)" "" "(SHARED-PR) the headline stays off the other PR"
shared_pr; STUB_CLOSE_FAIL=tk-conv run_signoff --conversation tk-conv --outcome "settled" "${RULED[@]}" --rework --pr-anchor tk-pr2
eq "$RC" 1 "(SHARED-PR-RERUN) a sign-off whose close does not land, after resolving the shared gate, stops short"
: > "$CALLS"
run_signoff --conversation tk-conv --outcome "settled" "${RULED[@]}" --rework --pr-anchor tk-pr2
eq "$RC" 0 "(SHARED-PR-RERUN) the re-run with the same --pr-anchor exits 0, the gate it already answered still reaching that PR"
has "$(calls)" "converse-rework --anchor tk-pr2 --ruling-bead tk-conv" "(SHARED-PR-RERUN) …and sends the rework to the PR it names again"
has "$OUT" "the ruling leaves the branch of tk-anc as it stands" "(SHARED-PR-RERUN) …with the subject's PR standing, as the first attempt said"
fresh; bead tk-anc; bead tk-pr2; setm tk-pr2 merge_result pull_request_pending
gate tk-sg approach; edge tk-anc blocks tk-sg; edge tk-pr2 blocks tk-sg
conv tk-conv tk-anc; edge tk-conv replies-to tk-sg
run_signoff --conversation tk-conv --outcome "settled" "${RULED[@]}"
eq "$RC" 2 "(SHARED-OTHER-PR) a ruling on a subject that is no PR, whose gate releases another bead's open PR, exits 2"
eq "$(writes)" 0 "(SHARED-OTHER-PR) …writing nothing"
eq "$(merge_held tk-pr2)" held "(SHARED-OTHER-PR) …so the gate still holds that PR's merge"
run_signoff --conversation tk-conv --outcome "settled" "${RULED[@]}" --retire duplicate --successor tk-anc
eq "$RC" 0 "(SHARED-OTHER-PR) --retire on that ruling exits 0"
has "$(calls)" "pr-dispose --anchor tk-pr2 --successor tk-anc --kind duplicate" "(SHARED-OTHER-PR) …retiring the one open PR the ruling reaches"

echo "# a re-run acts on the PR its ruling recorded, even once that PR's retirement has closed it"
# A record of the PR the store refuses stops the sign-off before it acts on the
# PR, with nothing else written.
epic_pr; STUB_UPDATE_FAIL_ON='gc.ruling_consequence=' run_signoff --conversation tk-conv --outcome "the member's PR moves to the new design" "${RETIRED[@]}" --retire not-needed
eq "$RC" 1 "(RECORD-REFUSED) a record of the PR the store refuses stops the sign-off"
has "$OUT" "could not be recorded on conversation tk-conv" "(RECORD-REFUSED) …saying so"
hasnt "$(calls)" "pr-dispose" "(RECORD-REFUSED) …before the retirement acts"
hasnt "$(calls)" "gate resolve" "(RECORD-REFUSED) …and before any gate is answered"

# An attempt that retires the member's PR and answers its gate, then stops
# because the conversation's close does not land, asks for a re-run. The
# retirement can be consummated before it, closing the member's anchor, which
# is then no open PR the ruling reaches. The re-run takes the PR from the
# record the first attempt wrote on the conversation, finds it closed and goes on,
# rather than falling back to the epic, which pr-dispose.sh refuses.
epic_pr; STUB_CLOSE_FAIL=tk-conv run_signoff --conversation tk-conv --outcome "the member's PR moves to the new design" "${RETIRED[@]}" --retire not-needed
eq "$RC" 1 "(RETIRED-RERUN) a sign-off that retired the member's PR, and whose close does not land, stops short"
eq "$(consequence "ruled: the work moved to the new design")" '{"act":"retire","anchor":"tk-mem"}' "(RECORD) the conversation records the PR its ruling's --retire acts on, under the ruling's answer"
case "$(calls)" in
  *"bd update tk-conv --set-metadata gc.ruling_consequence="*"pr-dispose --anchor tk-mem"*) ok "(RECORD) …before the retirement acts" ;;
  *) bad "(RECORD) the record should precede the retirement: $(calls)" ;;
esac
setf tk-mem status closed; edge tk-mem supersedes tk-conv
: > "$CALLS"
run_signoff --conversation tk-conv --outcome "the member's PR moves to the new design" "${RETIRED[@]}" --retire not-needed
eq "$RC" 0 "(RETIRED-RERUN) the re-run exits 0 though the retired member has closed since"
has "$OUT" "tk-mem, the PR an earlier attempt of this ruling recorded for its --retire, reads closed" "(RETIRED-RERUN) …finding the PR its ruling retired closed"
hasnt "$(calls)" "pr-dispose" "(RETIRED-RERUN) …disposing nothing again, and never the epic"
eq "$(field tk-conv status)" "closed" "(RETIRED-RERUN) …and closing the conversation"
shared_pr; STUB_CLOSE_FAIL=tk-conv run_signoff --conversation tk-conv --outcome "settled" "${RETIRED[@]}" --retire duplicate --successor tk-anc --pr-anchor tk-pr2
eq "$RC" 1 "(RETIRED-RERUN-PICK) a sign-off that retired the PR --pr-anchor names, and whose close does not land, stops short"
setf tk-pr2 status closed; edge tk-pr2 duplicates tk-anc
: > "$CALLS"
run_signoff --conversation tk-conv --outcome "settled" "${RETIRED[@]}" --retire duplicate --successor tk-anc --pr-anchor tk-pr2
eq "$RC" 0 "(RETIRED-RERUN-PICK) the re-run with the same --pr-anchor exits 0, the PR it names recovered from the record once closed"
hasnt "$(calls)" "pr-dispose" "(RETIRED-RERUN-PICK) …disposing nothing again"
has "$OUT" "the ruling leaves the branch of tk-anc as it stands" "(RETIRED-RERUN-PICK) …and the subject's PR still stands under the ruling"
epic_pr; REWORK_FAIL=1 run_signoff --conversation tk-conv --outcome "the epic takes option B" "${RULED[@]}" --rework
eq "$RC" 1 "(RECORD-OTHER-ANSWER) a rework that does not file stops the sign-off"
eq "$(json_get "$(consequence "ruled: fix the retry before the merge")" anchor)" "tk-mem" "(RECORD-OTHER-ANSWER) …after recording the PR it acted on"
run_signoff --conversation tk-conv --outcome "the epic takes option B" "${RULED[@]}" --no-rework
eq "$RC" 0 "(RECORD-OTHER-ANSWER) a re-run that answers --no-rework instead is not bound by the record, and exits 0"
has "$OUT" "the ruling leaves the branch of tk-mem as it stands" "(RECORD-OTHER-ANSWER) …the member's branch standing"

echo "# the rework or the retirement runs in the rig of the PR it acts on"
# The epic's conversation lives in rig-a (prefix tk). The member's PR and the
# gate that holds its merge live in rig-b (prefix rb), and the conversation
# replies to that gate across the stores.
rig_pr() {
    fresh; bead tk-epic epic; bead rb-mem; setm rb-mem merge_result pull_request_pending
    gate rb-mg design-choice; edge rb-mem blocks rb-mg
    conv tk-conv tk-epic; edge tk-conv replies-to rb-mg
}
rig_pr; run_signoff --conversation tk-conv --outcome "the epic takes option B" "${RULED[@]}" --rework
eq "$RC" 0 "(RIG-REWORK) a ruling whose gate in rig-b releases rig-b's open PR, with --rework, exits 0"
has "$(calls)" "converse-rework --anchor rb-mem --ruling-bead tk-conv" "(RIG-REWORK) the rework is filed on rig-b's PR, the rig-a conversation its provenance"
has "$(calls)" "converse-rework ran in GC_RIG=rig-b GC_RIG_ROOT=$RIG_B PWD=$RIG_B" "(RIG-REWORK) …and runs in rig-b: its store, its rig root and its checkout"
eq "$(headline tk-epic)" "the epic takes option B" "(RIG-REWORK) the headline stays on the epic in rig-a"
eq "$(field rb-mg status)" "closed" "(RIG-REWORK) …and the gate in rig-b is answered after the rework"
rig_pr; run_signoff --conversation tk-conv --outcome "the member's PR moves to the new design" "${RETIRED[@]}" --retire not-needed
eq "$RC" 0 "(RIG-RETIRE) the same ruling with --retire exits 0"
has "$(calls)" "pr-dispose --anchor rb-mem --successor tk-conv --kind not-needed" "(RIG-RETIRE) rig-b's PR is retired, the rig-a conversation its evidence"
has "$(calls)" "pr-dispose ran in GC_RIG=rig-b GC_RIG_ROOT=$RIG_B PWD=$RIG_B" "(RIG-RETIRE) …in rig-b"
fresh; bead tk-epic epic; bead zz-mem; setm zz-mem merge_result pull_request_pending
gate tk-mg design-choice; edge zz-mem blocks tk-mg
conv tk-conv tk-epic; edge tk-conv replies-to tk-mg
run_signoff --conversation tk-conv --outcome "the epic takes option B" "${RULED[@]}" --rework
eq "$RC" 1 "(RIG-UNRESOLVED) a PR whose rig cannot be resolved from its id stops the sign-off"
has "$OUT" "the rig that holds zz-mem could not be resolved" "(RIG-UNRESOLVED) …naming the PR"
eq "$(writes)" 0 "(RIG-UNRESOLVED) …before any write"
eq "$(field tk-mg status)" "open" "(RIG-UNRESOLVED) …so the gate still holds the PR's merge"

echo "# what a gate releases is read before any write"
epic_pr; STUB_FAIL_ON="dep list tk-mg --direction=up" run_signoff --conversation tk-conv --outcome "settled" "${RULED[@]}" --rework
eq "$RC" 1 "(RELEASED-UNREAD) a gate whose waiting beads do not read stops the sign-off"
has "$OUT" "NOT SIGNED OFF" "(RELEASED-UNREAD) …saying not to post the sign-off"
eq "$(writes)" 0 "(RELEASED-UNREAD) …and writes nothing"
epic_pr; STUB_SHOW_FAIL_ON=tk-mem run_signoff --conversation tk-conv --outcome "settled" "${RULED[@]}"
eq "$RC" 1 "(RELEASED-UNREAD) a bead the gate releases whose row does not read stops the sign-off"
eq "$(writes)" 0 "(RELEASED-UNREAD) …and writes nothing"
eq "$(field tk-mg status)" "open" "(RELEASED-UNREAD) …leaving the gate open"

echo "# a gate the ruling leaves owed stays open"
acceptance; gate tk-two later-question; edge tk-anc blocks tk-two; edge tk-conv replies-to tk-two
run_signoff --conversation tk-conv --outcome "settled the review, not the rollout" "${RULED[@]}" --leave tk-two
eq "$RC" 0 "(LEAVE) a sign-off that leaves one gate exits 0"
eq "$(field tk-rev status)" "closed" "(LEAVE) the gate the ruling answers is resolved"
eq "$(field tk-two status)" "open" "(LEAVE) the gate it leaves stays open"
eq "$(bedges tk-conv replies-to)" "tk-rev tk-two" "(LEAVE) …and its reply stays"

echo "# a gate that does not close, or a headline that does not land, stops the sign-off"
acceptance; STUB_GATE_RESOLVE_NOOP=tk-rev run_signoff --conversation tk-conv --outcome "settled" "${RULED[@]}"
eq "$RC" 1 "(UNCLOSED) a gate that does not close exits 1"
eq "$(field tk-conv status)" "in_progress" "(UNCLOSED) …and the conversation stays open for the re-run"
hasnt "$(calls)" "pr-sitting-comment" "(UNCLOSED) …with no reminder update"
acceptance; TAKEAWAY_FAIL=1 run_signoff --conversation tk-conv --outcome "settled" "${RULED[@]}"
eq "$RC" 1 "(HEADLINE) a headline that does not land exits 1"
eq "$(field tk-rev status)" "open" "(HEADLINE) …before any gate is resolved"
eq "$(field tk-conv status)" "in_progress" "(HEADLINE) …or the conversation closed"
# (HEADLINE-REFUSED) a headline update the store refuses. The takeaway exits
# non-zero, so the sign-off stops before any gate is resolved.
acceptance
bset tk-anc "notes=## Takeaway (converse, 2026-11-08T12:00:00Z)"$'\n'"the sitting before this one parked it"
STUB_UPDATE_FAIL_ON='## Takeaway (converse, ' TMPDIR="$TMP" run_signoff --conversation tk-conv --outcome "settled" "${RULED[@]}"
eq "$RC" 1 "(HEADLINE-REFUSED) a headline update the store refuses stops the sign-off"
has "$OUT" "could not write the headline on tk-anc" "(HEADLINE-REFUSED) …after the takeaway says so"
hasnt "$(calls)" "gate resolve" "(HEADLINE-REFUSED) …so no gate is resolved"
eq "$(field tk-rev status)" "open" "(HEADLINE-REFUSED) …the gate stays open and owed"
hasnt "$(calls)" "bd close tk-conv" "(HEADLINE-REFUSED) …and the conversation is not closed"
eq "$(headline tk-anc)" "the sitting before this one parked it" "(HEADLINE-REFUSED) …while the subject still carries the earlier headline"

echo "# a ruling on an armed subject leaves its arm to send it"
acceptance; setm tk-anc gc.dispatch_when_ready gc-toolkit/gc-toolkit.polecat
run_signoff --conversation tk-conv --outcome "settled" "${RULED[@]}"
eq "$RC" 0 "(ARMED) the sign-off on an armed subject exits 0"
eq "$(field tk-rev status)" "closed" "(ARMED) …resolving the gate, which is what lets the arm send the subject"
hasnt "$(calls)" "gc.routed_to" "(ARMED) …writing no route"
eq "$(meta tk-anc gc.dispatch_when_ready)" "gc-toolkit/gc-toolkit.polecat" "(ARMED) …and leaving the arm"

echo "# a ruling that leaves the subject waiting on work arms its validating closer"
# A report the sitting ruled on, its first reaction's gate, which the
# conversation replies to, and the work the sitting sent.
closer_case() {
    fresh; bead tk-sub; gate tk-g first-reaction; edge tk-sub blocks tk-g
    conv tk-conv tk-sub; edge tk-conv replies-to tk-g
    bead tk-work
}
SENT=(--ruled yes --ruling "build the fix" --waiting-on tk-work)
BRIEF="tk-work keeps what is typed in the dialog; check that a press outside it no longer drops the values"
CLOSER_ARGS='["--on","mol-validate-close"]'
briefs() { field "$1" notes | grep -c '## Close brief' || true; }
# labelled <id> <label>... — the bead carries these labels.
# labels <id> — the bead's labels, as a JSON array.
labelled() { local id="$1" j; shift; j=$(printf '"%s",' "$@"); bset "$id" "labels:=[${j%,}]"; }
labels() { local l; l=$(field "$1" labels); printf '%s' "${l:-[]}"; }
# latest <id> — the bead's latest close brief, its last `## Close brief (`
# heading and all that follows it, which the validating closer checks.
latest() { field "$1" notes | awk '/^## Close brief \(/ { s = ""; on = 1 } on { s = s $0 "\n" } END { printf "%s", s }'; }
# sent_closer — the deferred-dispatch pass has sent the subject's closer: it
# retired the arm with the note the real pass appends.
sent_closer() {
    bunset tk-sub metadata.gc.dispatch_when_ready metadata.gc.dispatch_when_ready_args
    bset tk-sub "notes=$(field tk-sub notes)"$'\n'"deferred-dispatch: dispatch record cleared at 2026-11-09T13:00:00Z — dispatched to rig-a/gc-toolkit.polecat by the deferred-dispatch reconcile pass"
}
closer_case
run_signoff --conversation tk-conv --outcome "ruled — a fix is building" "${SENT[@]}"
eq "$RC" 2 "(CLOSER-BRIEF-OWED) a ruling that leaves the subject waiting on work, with no --close-brief, exits 2"
has "$OUT" "Re-run with --close-brief" "(CLOSER-BRIEF-OWED) …naming the brief it needs"
eq "$(writes)" 0 "(CLOSER-BRIEF-OWED) …and writes nothing"
closer_case
run_signoff --conversation tk-conv --outcome "ruled — a fix is building" "${SENT[@]}" --close-brief "$BRIEF"
eq "$RC" 0 "(CLOSER) the sign-off exits 0"
has "$(field tk-sub notes)" "## Close brief (held on tk-work, " "(CLOSER) the subject's notes carry a close brief held on the work"
has "$(field tk-sub notes)" "$BRIEF" "(CLOSER) …with the sitting's brief"
eq "$(meta tk-sub gc.dispatch_when_ready)" "rig-a/gc-toolkit.polecat" "(CLOSER) the subject is armed to its own rig's polecat pool"
eq "$(meta tk-sub gc.dispatch_when_ready_args)" "$CLOSER_ARGS" "(CLOSER) …to send it the validating closer"
has "$(grep '^gctk bead arm' "$CALLS")" "--db $RIG_A/.beads" "(CLOSER) …in its own rig's store"
eq "$(field tk-g status)/$(field tk-conv status)" "closed/closed" "(CLOSER) the ruling answers the gate and closes the conversation"
has "$(acts tk-conv)" "Arranged the check that closes this once the work it waits on lands." "(CLOSER) the arm is one of the visit's actions"
hasnt "$(calls)" "--remove-label" "(CLOSER) …and a subject that carries no hold has no label removed"
case "$(calls)" in
  *"gctk bead takeaway tk-sub"*"--waiting-on tk-work"*"## Close brief"*"gctk bead arm tk-sub"*"gate resolve tk-g"*"bd close tk-conv"*) ok "(CLOSER-ORDER) the headline and its edge, then the brief, then the arm, then the gate and the close" ;;
  *) bad "(CLOSER-ORDER) the writes ran out of order: $(calls)" ;;
esac
ARMS=$(grep -c '^gctk bead arm' "$CALLS" || true)
run_signoff --conversation tk-conv --outcome "ruled — a fix is building" "${SENT[@]}" --close-brief "$BRIEF"
eq "$RC" 0 "(CLOSER-RERUN) a re-run of the sign-off exits 0"
eq "$(briefs tk-sub)" 1 "(CLOSER-RERUN) …writing the brief no second time"
eq "$(grep -c '^gctk bead arm' "$CALLS")" "$ARMS" "(CLOSER-RERUN) …and arming no second time"
has "$OUT" "tk-sub's validating closer is already armed" "(CLOSER-RERUN) …saying the closer is already armed"

closer_case
run_signoff --conversation tk-conv --answer tk-g --ruling "build the fix" --outcome "ruled — a fix is building" --waiting-on tk-work --close-brief "$BRIEF"
eq "$RC" 0 "(CLOSER-ANSWER) a ruling on a turn that does not sign off exits 0"
eq "$(meta tk-sub gc.dispatch_when_ready_args)" "$CLOSER_ARGS" "(CLOSER-ANSWER) …arming the subject's validating closer"
eq "$(field tk-g status)/$(field tk-conv status)" "closed/in_progress" "(CLOSER-ANSWER) …answering the gate and leaving the conversation open"

closer_case
STUB_UPDATE_FAIL_ON='## Close brief' run_signoff --conversation tk-conv --outcome "x" "${SENT[@]}" --close-brief "$BRIEF"
eq "$RC" 1 "(CLOSER-BRIEF-REFUSED) a close brief the store refuses stops the sign-off"
hasnt "$(calls)" "gctk bead arm" "(CLOSER-BRIEF-REFUSED) …before the arm"
eq "$(field tk-g status)/$(field tk-conv status)" "open/in_progress" "(CLOSER-BRIEF-REFUSED) …with the gate and the conversation still open"
closer_case
ARM_FAIL=1 run_signoff --conversation tk-conv --outcome "x" "${SENT[@]}" --close-brief "$BRIEF"
eq "$RC" 1 "(CLOSER-ARM-FAILS) an arm that does not land stops the sign-off"
has "$OUT" "NOT SIGNED OFF" "(CLOSER-ARM-FAILS) …saying not to post the sign-off"
eq "$(field tk-g status)/$(field tk-conv status)" "open/in_progress" "(CLOSER-ARM-FAILS) …before any gate is answered"
run_signoff --conversation tk-conv --outcome "x" "${SENT[@]}" --close-brief "$BRIEF"
eq "$RC/$(meta tk-sub gc.dispatch_when_ready_args)" "0/$CLOSER_ARGS" "(CLOSER-ARM-FAILS) the re-run arms the closer and signs off"
eq "$(briefs tk-sub)" 1 "(CLOSER-ARM-FAILS) …keeping the one brief the first attempt wrote"

# A city names the key it imports the pack under, so the closer's pool is the
# one the roster names in the subject's rig under that key.
closer_case
printf '{"agents":[{"qualified_name":"rig-a/kit.polecat"},{"qualified_name":"rig-b/kit.polecat"}]}\n' > "$TMP/agents-kit.json"
STUB_AGENTS="$TMP/agents-kit.json" run_signoff --conversation tk-conv --outcome "ruled — a fix is building" "${SENT[@]}" --close-brief "$BRIEF"
eq "$RC" 0 "(CLOSER-BINDING) a city that imports the pack under another key signs off"
eq "$(meta tk-sub gc.dispatch_when_ready)" "rig-a/kit.polecat" "(CLOSER-BINDING) …arming the closer to its rig's pool under that key"
closer_case
printf '{"agents":[{"qualified_name":"rig-b/gc-toolkit.polecat"}]}\n' > "$TMP/agents-none.json"
STUB_AGENTS="$TMP/agents-none.json" run_signoff --conversation tk-conv --outcome "x" "${SENT[@]}" --close-brief "$BRIEF"
eq "$RC" 1 "(CLOSER-NO-POOL) a rig the roster names no polecat pool in stops the sign-off"
hasnt "$(calls)" "gctk bead arm" "(CLOSER-NO-POOL) …before the arm"
eq "$(field tk-g status)/$(field tk-conv status)" "open/in_progress" "(CLOSER-NO-POOL) …with the gate and the conversation still open"
closer_case
STUB_SHOW_FAIL_ON=tk-work run_signoff --conversation tk-conv --outcome "x" "${SENT[@]}" --close-brief "$BRIEF"
eq "$RC" 1 "(CLOSER-UNREAD) a wait that does not read stops the sign-off"
eq "$(writes)" 0 "(CLOSER-UNREAD) …before any write"
closer_case
TAKEAWAY_FAIL=1 run_signoff --conversation tk-conv --outcome "x" "${SENT[@]}" --close-brief "$BRIEF"
eq "$RC" 1 "(CLOSER-HEADLINE) a headline that does not land stops the sign-off"
eq "$(briefs tk-sub)/$(meta tk-sub gc.dispatch_when_ready)" "0/" "(CLOSER-HEADLINE) …before the brief and the arm"

closer_case
setf tk-sub notes "## Close brief (held on tk-old, 2026-11-01T09:00:00Z)
tk-old saves the draft; check that a reload keeps it
The sitting's notes: $BRIEF"
run_signoff --conversation tk-conv --outcome "ruled — a fix is building" "${SENT[@]}" --close-brief "$BRIEF"
eq "$RC" 0 "(CLOSER-BRIEF-LATEST) a subject whose notes carry the brief's words outside a brief held on the work signs off"
eq "$(briefs tk-sub)" 2 "(CLOSER-BRIEF-LATEST) …appending the brief rather than taking those words for it"
has "$(latest tk-sub)" "## Close brief (held on tk-work, " "(CLOSER-BRIEF-LATEST) …so the latest brief, the one the closer checks, is held on the work"
has "$(latest tk-sub)" "$BRIEF" "(CLOSER-BRIEF-LATEST) …and carries the sitting's brief"
hasnt "$(latest tk-sub)" "tk-old" "(CLOSER-BRIEF-LATEST) …and not the older claim"
closer_case
setf tk-sub notes "## Close brief (held on tk-work, 2026-11-01T09:00:00Z)
$BRIEF
## Close brief (first reaction, 2026-11-02T09:00:00Z)
the reaction saw no work left"
run_signoff --conversation tk-conv --outcome "ruled — a fix is building" "${SENT[@]}" --close-brief "$BRIEF"
eq "$RC/$(briefs tk-sub)" "0/3" "(CLOSER-BRIEF-LATEST) the brief under a later brief is appended again"
has "$(latest tk-sub)" "## Close brief (held on tk-work, " "(CLOSER-BRIEF-LATEST) …so it is the latest again"
closer_case
setf tk-sub notes "## Close brief (held on tk-work, 2026-11-01T09:00:00Z)
$BRIEF
and check that the dialog keeps its size"
run_signoff --conversation tk-conv --outcome "ruled — a fix is building" "${SENT[@]}" --close-brief "$BRIEF"
eq "$RC/$(briefs tk-sub)" "0/2" "(CLOSER-BRIEF-LATEST) a latest brief that only begins with this one is not this one, so the brief is appended"
closer_case
STUB_GATE_RESOLVE_NOOP=tk-g run_signoff --conversation tk-conv --outcome "ruled — a fix is building" "${SENT[@]}" --close-brief "$BRIEF"
eq "$RC" 1 "(CLOSER-RERUN-ARMED) a gate that does not close stops the sign-off after the brief and the arm"
has "$(field tk-sub notes)" "$BRIEF
deferred-dispatch: dispatch armed by" "(CLOSER-RERUN-ARMED) …whose note follows the brief"
ARMS=$(grep -c '^gctk bead arm' "$CALLS" || true)
run_signoff --conversation tk-conv --outcome "ruled — a fix is building" "${SENT[@]}" --close-brief "$BRIEF"
eq "$RC/$(field tk-g status)" "0/closed" "(CLOSER-RERUN-ARMED) the re-run signs off"
eq "$(briefs tk-sub)" 1 "(CLOSER-RERUN-ARMED) …taking the brief before the arm's note for this one, and writing it no second time"
eq "$(grep -c '^gctk bead arm' "$CALLS")" "$ARMS" "(CLOSER-RERUN-ARMED) …and arming no second time"
closer_case; bead tk-more
setf tk-sub notes "## Close brief (held on tk-work, 2026-11-01T09:00:00Z)
$BRIEF"
run_signoff --conversation tk-conv --outcome "ruled — a fix is building" --ruled yes --ruling "build both" --waiting-on tk-work --waiting-on tk-more --close-brief "$BRIEF"
eq "$RC/$(briefs tk-sub)" "0/2" "(CLOSER-BRIEF-WAITS) the same brief held on other work is appended again"
has "$(latest tk-sub)" "## Close brief (held on tk-work,tk-more, " "(CLOSER-BRIEF-WAITS) …held on all the work this ruling leaves it waiting on"

# The arm an answer made has sent the closer, the work has closed, and the
# sitting signs off while the closer still runs. The sign-off reads no run, so
# it arms the closer again, and Gas City refuses that second launch while the
# run is live.
closer_case
run_signoff --conversation tk-conv --answer tk-g --ruling "build the fix" --outcome "ruled — a fix is building" --waiting-on tk-work --close-brief "$BRIEF"
setf tk-work status closed; sent_closer
ARMS=$(grep -c '^gctk bead arm' "$CALLS" || true)
run_signoff --conversation tk-conv --outcome "ruled — a fix is building" "${SENT[@]}" --close-brief "$BRIEF"
eq "$RC/$(meta tk-sub gc.dispatch_when_ready_args)" "0/$CLOSER_ARGS" "(CLOSER-SENT) the sign-off after the arm has sent the closer exits 0 and arms the closer again"
eq "$(grep -c '^gctk bead arm' "$CALLS")" "$((ARMS + 1))" "(CLOSER-SENT) …once"
eq "$(briefs tk-sub)/$(field tk-conv status)" "1/closed" "(CLOSER-SENT) …keeping the one brief the answer wrote, and closing the conversation"

# A subject held for placement: the deferred-dispatch pass sends no arm while
# hold:mayor holds it, in any spelling, so the sign-off lifts every spelling
# once the arm stands.
closer_case; labelled tk-sub hold:mayor learning Hold:Mayor
run_signoff --conversation tk-conv --outcome "ruled — a fix is building" "${SENT[@]}" --close-brief "$BRIEF"
eq "$RC" 0 "(CLOSER-HOLD) the sign-off on a subject held for placement exits 0"
eq "$(labels tk-sub)" '["learning"]' "(CLOSER-HOLD) …lifting each spelling of hold:mayor and keeping its other labels"
eq "$(grep -c -e '--remove-label' "$CALLS")" 1 "(CLOSER-HOLD) …in one write"
has "$(grep -e '--remove-label' "$CALLS")" "--db $RIG_A/.beads" "(CLOSER-HOLD) …in its own rig's store"
has "$OUT" "lifted hold:mayor from tk-sub" "(CLOSER-HOLD) …saying so"
case "$(calls)" in
  *"gctk bead arm tk-sub"*"--remove-label hold:mayor --remove-label Hold:Mayor"*"gate resolve tk-g"*"bd close tk-conv"*) ok "(CLOSER-HOLD) …after the arm and before any gate is answered" ;;
  *) bad "(CLOSER-HOLD) the lift ran out of order: $(calls)" ;;
esac
closer_case; labelled tk-sub Hold:Mayor
STUB_UPDATE_FAIL_ON='--remove-label' run_signoff --conversation tk-conv --outcome "ruled — a fix is building" "${SENT[@]}" --close-brief "$BRIEF"
eq "$RC" 1 "(CLOSER-HOLD-REFUSED) a lift the store refuses stops the sign-off"
has "$OUT" "NOT SIGNED OFF" "(CLOSER-HOLD-REFUSED) …saying not to post the sign-off"
has "$OUT" "gc bd update tk-sub --db $(printf '%q' "$RIG_A/.beads") --remove-label Hold:Mayor" "(CLOSER-HOLD-REFUSED) …and naming the lift by hand"
eq "$(meta tk-sub gc.dispatch_when_ready_args)/$(labels tk-sub)" "$CLOSER_ARGS/[\"Hold:Mayor\"]" "(CLOSER-HOLD-REFUSED) …once the arm has landed, with the hold still on"
eq "$(field tk-g status)/$(field tk-conv status)" "open/in_progress" "(CLOSER-HOLD-REFUSED) …before any gate is answered"
hasnt "$(acts tk-conv)" "Arranged the check" "(CLOSER-HOLD-REFUSED) …and before the arrangement is recorded"
ARMS=$(grep -c '^gctk bead arm' "$CALLS" || true)
run_signoff --conversation tk-conv --outcome "ruled — a fix is building" "${SENT[@]}" --close-brief "$BRIEF"
eq "$RC/$(labels tk-sub)" "0/[]" "(CLOSER-HOLD-REFUSED) the re-run lifts the hold and signs off"
eq "$(briefs tk-sub)/$(grep -c '^gctk bead arm' "$CALLS")" "1/$ARMS" "(CLOSER-HOLD-REFUSED) …writing the brief and the arm no second time"
eq "$(field tk-g status)/$(field tk-conv status)" "closed/closed" "(CLOSER-HOLD-REFUSED) …then answering the gate and closing the conversation"
# The labels are read again once the arm stands, the subject's second read.
closer_case; labelled tk-sub hold:mayor
STUB_HOOK_AT="show tk-sub" STUB_HOOK="$TMP/second-fails" run_signoff --conversation tk-conv --outcome "ruled — a fix is building" "${SENT[@]}" --close-brief "$BRIEF"
eq "$RC" 1 "(CLOSER-HOLD-UNREAD) labels that do not read once the arm stands stop the sign-off"
has "$OUT" "tk-sub's labels could not be read" "(CLOSER-HOLD-UNREAD) …saying the labels did not read"
eq "$(labels tk-sub)/$(field tk-g status)/$(field tk-conv status)" '["hold:mayor"]/open/in_progress' "(CLOSER-HOLD-UNREAD) …with the hold on and every gate open"

closer_case
run_signoff --conversation tk-conv --outcome "x" --waiting-on tk-work --close-brief "$BRIEF"
eq "$RC" 2 "(CLOSER-USAGE) --close-brief without a ruling exits 2"
run_signoff --conversation tk-conv --outcome "x" --ruled yes --ruling "settled" --no-wait --close-brief "$BRIEF"
eq "$RC" 2 "(CLOSER-USAGE) --close-brief without --waiting-on exits 2"
eq "$(writes)" 0 "(CLOSER-USAGE) …and neither writes anything"
closer_case; gate tk-ask decision.tk-sub
run_signoff --conversation tk-conv --outcome "x" --ruled yes --ruling "the owner decides" --waiting-on tk-ask
eq "$RC/$(meta tk-sub gc.dispatch_when_ready)" "0/" "(CLOSER-GATE) a wait on a gate, which a person owes, arms no closer and needs no brief"
closer_case; gate tk-ask decision.tk-sub
run_signoff --conversation tk-conv --outcome "x" --ruled yes --ruling "the owner decides" --waiting-on tk-ask --close-brief "$BRIEF"
eq "$RC/$(writes)" "2/0" "(CLOSER-GATE) …and a --close-brief beside it exits 2, writing nothing"
closer_case; bead rb-work
run_signoff --conversation tk-conv --outcome "x" --ruled yes --ruling "build it there" --waiting-on rb-work --close-brief "$BRIEF"
eq "$RC/$(writes)" "2/0" "(CLOSER-CROSS-STORE) a --close-brief whose only wait is in another store exits 2, writing nothing"

closer_case; setm tk-sub gc.dispatch_when_ready rig-a/gc-toolkit.polecat; setm tk-sub gc.dispatch_when_ready_args '["--on","mol-polecat-work"]'
run_signoff --conversation tk-conv --outcome "ruled — builds once tk-work lands" "${SENT[@]}"
eq "$RC" 0 "(CLOSER-ELSEWHERE) a subject armed to another dispatch signs off with no brief"
has "$OUT" "no validating closer is armed for tk-sub: it has a dispatch path (gc.dispatch_when_ready=rig-a/gc-toolkit.polecat)" "(CLOSER-ELSEWHERE) …saying why no closer is armed"
eq "$(meta tk-sub gc.dispatch_when_ready_args)" '["--on","mol-polecat-work"]' "(CLOSER-ELSEWHERE) …and leaving that arm as it is"
hasnt "$(calls)" "gctk bead arm" "(CLOSER-ELSEWHERE) …arming nothing"
closer_case; setm tk-sub gc.dispatch_when_ready rig-a/gc-toolkit.polecat; setm tk-sub gc.dispatch_when_ready_args '["--on","mol-polecat-work"]'
run_signoff --conversation tk-conv --outcome "x" "${SENT[@]}" --close-brief "$BRIEF"
eq "$RC/$(writes)" "2/0" "(CLOSER-ELSEWHERE) …and a --close-brief there exits 2, writing nothing"
closer_case; setf tk-sub issue_type epic
run_signoff --conversation tk-conv --outcome "x" "${SENT[@]}"
eq "$RC/$(meta tk-sub gc.dispatch_when_ready)" "0/" "(CLOSER-EPIC) an epic subject, whose members carry it, gets no closer"
closer_case; setf tk-sub assignee gc-toolkit.mechanik
run_signoff --conversation tk-conv --outcome "x" "${SENT[@]}"
eq "$RC/$(meta tk-sub gc.dispatch_when_ready)" "0/" "(CLOSER-ASSIGNED) an assigned subject, whose hook offers it, gets no closer"
closer_case; setm tk-sub gc.routed_to rig-a/gc-toolkit.polecat
run_signoff --conversation tk-conv --outcome "x" "${SENT[@]}"
eq "$RC/$(meta tk-sub gc.dispatch_when_ready)" "0/" "(CLOSER-ROUTED) a routed subject, whose pool claims it and which arm refuses, gets no closer"
has "$OUT" "no validating closer is armed for tk-sub: it has a dispatch path (gc.routed_to=rig-a/gc-toolkit.polecat)" "(CLOSER-ROUTED) …saying why"
closer_case; setf tk-sub status deferred
run_signoff --conversation tk-conv --outcome "x" "${SENT[@]}"
eq "$RC/$(meta tk-sub gc.dispatch_when_ready)" "0/" "(CLOSER-STATUS) a subject at a status other than open, which arm refuses, gets no closer"
has "$OUT" "no validating closer is armed for tk-sub: it is deferred" "(CLOSER-STATUS) …saying why"
open_pr; bead tk-work
run_signoff --conversation tk-conv --outcome "x" --ruled yes --ruling "land it once the fix is in" --waiting-on tk-work --no-rework
eq "$RC/$(meta tk-anc gc.dispatch_when_ready)" "0/" "(CLOSER-PR) an open PR, which the refinery closes on its merge, gets no closer"
# Accept only answers the question of a recommendation with no formula, so a
# ruling that takes one beside a wait on work leaves the subject to whatever
# else sends it on, and to its closer where nothing does.
closer_case; setm tk-sub gc.recommendation '{"sentence":"let the fix run once you answer","gate":"tk-g"}'
run_signoff --conversation tk-conv --outcome "x" "${SENT[@]}" --accept
eq "$RC/$(writes)" "2/0" "(CLOSER-ACCEPT) a ruling that takes a recommendation with no formula and leaves the subject waiting on work, with nothing else to send it on, exits 2, writing nothing"
has "$OUT" "Re-run with --close-brief" "(CLOSER-ACCEPT) …asking for the brief its closer checks"
run_signoff --conversation tk-conv --outcome "x" "${SENT[@]}" --accept --close-brief "$BRIEF"
eq "$RC/$(meta tk-sub gc.dispatch_when_ready_args)" "0/$CLOSER_ARGS" "(CLOSER-ACCEPT) …and with the brief signs off, arming the subject's validating closer"
eq "$(briefs tk-sub)/$(meta tk-sub gc.recommendation)" "1/" "(CLOSER-ACCEPT) …writing the brief, and taking the recommendation"
case "$(calls)" in
  *"gctk bead arm tk-sub"*"gctk bead accept tk-g"*"bd close tk-conv"*) ok "(CLOSER-ACCEPT) …the arm before Accept answers the question" ;;
  *) bad "(CLOSER-ACCEPT) the arm and Accept ran out of order: $(calls)" ;;
esac
closer_case; setm tk-sub gc.recommendation '{"sentence":"let the fix run once you answer","gate":"tk-g"}'; setf tk-sub assignee gc-toolkit.mechanik
run_signoff --conversation tk-conv --outcome "x" "${SENT[@]}" --accept
eq "$RC/$(meta tk-sub gc.dispatch_when_ready)" "0/" "(CLOSER-ACCEPT-ASSIGNED) a ruling that takes it on an assigned subject, whose hook offers it, arms no closer"
has "$OUT" "no validating closer is armed for tk-sub: it is assigned to gc-toolkit.mechanik" "(CLOSER-ACCEPT-ASSIGNED) …saying why"
eq "$(meta tk-sub gc.recommendation)/$(field tk-conv status)" "/closed" "(CLOSER-ACCEPT-ASSIGNED) …taking the recommendation and closing the conversation"
closer_case; setm tk-sub gc.recommendation '{"sentence":"build the fix","formula":"mol-fix","gate":"tk-g"}'
run_signoff --conversation tk-conv --outcome "x" "${SENT[@]}" --accept
eq "$RC/$(writes)" "2/0" "(ACCEPT-WAITING) a ruling that takes a formula's recommendation and leaves the subject waiting on work exits 2, writing nothing"
has "$OUT" "this ruling leaves tk-sub waiting on tk-work" "(ACCEPT-WAITING) …saying the formula would start ahead of that work"

fresh; bead hq-sub; gate hq-g first-reaction; edge hq-sub blocks hq-g
conv hq-conv hq-sub; edge hq-conv replies-to hq-g; bead hq-work
run_signoff --conversation hq-conv --outcome "x" --ruled yes --ruling "build the fix" --waiting-on hq-work
eq "$RC" 2 "(CLOSER-HQ) a subject in the city's own store, whose closer no pool runs, exits 2"
has "$OUT" "city's own store" "(CLOSER-HQ) …saying a person closes it, through a human gate"
eq "$(writes)" 0 "(CLOSER-HQ) …and writes nothing"

echo "# a ruling on an open PR says whether its branch changes"
acceptance; setm tk-anc merge_result pull_request_pending; setm tk-anc pr_number 41
run_signoff --conversation tk-conv --outcome "settled" "${RULED[@]}"
eq "$RC" 2 "(OPEN-PR) a ruled sign-off on an open PR with neither --rework nor --no-rework exits 2"
eq "$(writes)" 0 "(OPEN-PR) …writing nothing"
run_signoff --conversation tk-conv --outcome "settled" "${RULED[@]}" --rework
eq "$RC" 0 "(REWORK) --rework exits 0"
has "$(calls)" "converse-rework --anchor tk-anc --ruling-bead tk-conv --ruling fix the retry before the merge" "(REWORK) the rework is filed with the conversation as its source ruling bead"
has "$(nth_write 1)" "bd update tk-conv --set-metadata gc.ruling_consequence=" "(REWORK) the PR it acts on is recorded on the conversation first"
has "$(nth_write 2)" "converse-rework --anchor tk-anc" "(REWORK) …then the rework runs, before every other write"
has "$(calls)" "converse-rework ran in GC_RIG=rig-a GC_RIG_ROOT=$RIG_A PWD=$RIG_A" "(REWORK) …in the rig of the PR it acts on"
eq "$(acts tk-conv)" "Sent PR #41 back for rework.|Ruled: fix the retry before the merge" "(REWORK) …and the conversation records the PR it sent back, then the ruling"
# The same sign-off run again once the rework has landed and the PR merged: the
# record names the PR, which reads closed, so nothing acts on it again, and the
# conversation keeps the action the first attempt recorded.
setf tk-anc status closed; setm tk-anc merge_result merged
: > "$CALLS"
run_signoff --conversation tk-conv --outcome "settled" "${RULED[@]}" --rework
eq "$RC" 0 "(REWORK-RETRY) the same sign-off, run again once the PR has merged, exits 0"
has "$OUT" "tk-anc, the PR an earlier attempt of this ruling recorded for its --rework, reads closed" "(REWORK-RETRY) …finding the PR closed"
hasnt "$(calls)" "converse-rework" "(REWORK-RETRY) …filing no second rework"
hasnt "$(calls)" "bd comment " "(REWORK-RETRY) …recording no action again"
eq "$(acts tk-conv)" "Sent PR #41 back for rework.|Ruled: fix the retry before the merge" "(REWORK-RETRY) …so the conversation still lists the rework among its actions"
has "$(grep '^pr-sitting-comment' "$CALLS")" "refresh --sitting tk-conv" "(REWORK-RETRY) …and the comment is drawn again from it"
# The record names the rework once it is filed. A sign-off that stops after
# it, run again once the rework has closed with the PR still open, files no
# second rework and goes on to sign off.
acceptance; setm tk-anc merge_result pull_request_pending; setm tk-anc pr_number 41
TAKEAWAY_FAIL=1 run_signoff --conversation tk-conv --outcome "settled" "${RULED[@]}" --rework
eq "$RC" 1 "(REWORK-CLOSED) a sign-off that stops after its rework is filed exits 1"
eq "$(consequence "ruled: fix the retry before the merge")" '{"act":"rework","anchor":"tk-anc","child":"tk-child"}' "(REWORK-CLOSED) …with the rework recorded under its ruling"
setf tk-child status closed
: > "$CALLS"
run_signoff --conversation tk-conv --outcome "settled" "${RULED[@]}" --rework
eq "$RC" 0 "(REWORK-CLOSED) the same sign-off, run once its rework has closed, exits 0"
hasnt "$(calls)" "converse-rework" "(REWORK-CLOSED) …filing no second rework and superseding no review"
eq "$(acts tk-conv)" "Sent PR #41 back for rework.|Ruled: fix the retry before the merge" "(REWORK-CLOSED) …recording the rework once"
eq "$(field tk-conv status)" "closed" "(REWORK-CLOSED) …and closing the conversation"
# A record the store refuses stops the sign-off before the headline.
acceptance; setm tk-anc merge_result pull_request_pending
STUB_UPDATE_FAIL_ON='"child":"tk-child"' run_signoff --conversation tk-conv --outcome "settled" "${RULED[@]}" --rework
eq "$RC" 1 "(REWORK-RECORD-REFUSED) a rework whose record the store refuses exits 1"
has "$OUT" "the store refused its record on conversation tk-conv" "(REWORK-RECORD-REFUSED) …saying so"
hasnt "$(calls)" "gctk bead takeaway" "(REWORK-RECORD-REFUSED) …with no headline written"
eq "$(field tk-rev status)" "open" "(REWORK-RECORD-REFUSED) …and no gate resolved"
# A recorded rework that does not read stops a re-run before any write.
acceptance; setm tk-anc merge_result pull_request_pending
TAKEAWAY_FAIL=1 run_signoff --conversation tk-conv --outcome "settled" "${RULED[@]}" --rework
: > "$CALLS"
STUB_SHOW_FAIL_ON=tk-child run_signoff --conversation tk-conv --outcome "settled" "${RULED[@]}" --rework
eq "$RC" 1 "(REWORK-RECORD-UNREAD) a re-run whose recorded rework does not read exits 1"
has "$OUT" "could not be read to tell whether it has closed" "(REWORK-RECORD-UNREAD) …saying so"
eq "$(writes)" 0 "(REWORK-RECORD-UNREAD) …writing nothing"
# An attempt that stops after its rework is filed and before the record names
# it leaves the record naming the PR alone. Run again, open or closed, the
# writer finds that ask by its source and reason and files nothing, and the
# record names it.
acceptance; setm tk-anc merge_result pull_request_pending
STUB_UPDATE_FAIL_ON='"child":"tk-child"' run_signoff --conversation tk-conv --outcome "settled" "${RULED[@]}" --rework
eq "$RC" 1 "(REWORK-WINDOW) an attempt whose rework's record the store refuses exits 1"
eq "$(consequence "ruled: fix the retry before the merge")" '{"act":"rework","anchor":"tk-anc"}' "(REWORK-WINDOW) …leaving the record naming the PR and no rework"
: > "$CALLS"
run_signoff --conversation tk-conv --outcome "settled" "${RULED[@]}" --rework
eq "$RC" 0 "(REWORK-WINDOW-OPEN) the same sign-off, run while that rework is open, exits 0"
has "$(calls)" "converse-rework --anchor tk-anc --ruling-bead tk-conv" "(REWORK-WINDOW-OPEN) …sending the ruling to the writer, which finds the open ask"
eq "$(consequence "ruled: fix the retry before the merge")" '{"act":"rework","anchor":"tk-anc","child":"tk-child"}' "(REWORK-WINDOW-OPEN) …and recording it"
acceptance; setm tk-anc merge_result pull_request_pending
STUB_UPDATE_FAIL_ON='"child":"tk-child"' run_signoff --conversation tk-conv --outcome "settled" "${RULED[@]}" --rework
setf tk-child status closed
: > "$CALLS"
run_signoff --conversation tk-conv --outcome "settled" "${RULED[@]}" --rework
eq "$RC" 0 "(REWORK-WINDOW-CLOSED) the same sign-off, run once that rework has closed, exits 0"
eq "$(consequence "ruled: fix the retry before the merge")" '{"act":"rework","anchor":"tk-anc","child":"tk-child"}' "(REWORK-WINDOW-CLOSED) …recording the ask the writer found"
eq "$(field tk-conv status)" "closed" "(REWORK-WINDOW-CLOSED) …and closing the conversation"
acceptance; setm tk-anc merge_result pull_request_pending
REWORK_FAIL=1 run_signoff --conversation tk-conv --outcome "settled" "${RULED[@]}" --rework
eq "$RC" 1 "(REWORK-FAIL) a rework that does not file exits 1"
has "$OUT" "REWORK NOT COMPLETE on tk-anc" "(REWORK-FAIL) …saying so"
hasnt "$(calls)" "gctk bead takeaway" "(REWORK-FAIL) …with no headline written"
eq "$(field tk-rev status)" "open" "(REWORK-FAIL) …no gate resolved"
eq "$(field tk-conv status)" "in_progress" "(REWORK-FAIL) …and the conversation open"
acceptance; setm tk-anc merge_result pull_request_pending
run_signoff --conversation tk-conv --outcome "settled" "${RULED[@]}" --no-rework
eq "$RC" 0 "(NO-REWORK) --no-rework exits 0"
eq "$(acts tk-conv)" "Ruled: fix the retry before the merge" "(NO-REWORK) …and the ruling is the only action recorded, since the branch stands"

echo "# a conversation on a PR's review reaches the PR whose merge it holds"
# A conversation on an open PR's review holds the PR's merge through the
# anchor's blocks edge onto the conversation (gc-helm.sh open), so its ruling
# says what it does to that PR, which it reaches through nothing else.
held_review() {
    fresh; bead tk-anc; setm tk-anc merge_result pull_request_pending; setm tk-anc pr_number 41
    bead tk-rw; setm tk-rw task_kind review; setm tk-rw anchor_bead tk-anc
    conv tk-conv tk-rw
}
held_review; edge tk-anc blocks tk-conv
run_signoff --conversation tk-conv --outcome "settled" "${RULED[@]}"
eq "$RC" 2 "(HELD-PR) a ruled sign-off in a conversation that holds a PR's merge, with none of --rework, --no-rework and --retire, exits 2"
has "$OUT" "this ruling reaches tk-anc, each an open PR, as its subject, as the PR whose merge this conversation holds" "(HELD-PR) …naming the PR it holds"
eq "$(writes)" 0 "(HELD-PR) …writing nothing"
run_signoff --conversation tk-conv --outcome "settled" "${RULED[@]}" --rework
eq "$RC" 0 "(HELD-PR) --rework exits 0"
has "$(calls)" "converse-rework --anchor tk-anc --ruling-bead tk-conv" "(HELD-PR) …filing the rework against the PR's anchor"
eq "$(field tk-conv status)" "closed" "(HELD-PR) …and closing the conversation, whose close frees the merge"
hasnt "$(calls)" "bd dep remove" "(HELD-PR) …with no write to the edge"
held_review
run_signoff --conversation tk-conv --outcome "settled" "${RULED[@]}"
eq "$RC" 0 "(HELD-PR-LIFTED) once a sitting lifted the hold, the ruling reaches no PR through it and exits 0"
eq "$(field tk-conv status)" "closed" "(HELD-PR-LIFTED) …closing the conversation"

echo "# two conversations on one PR: each ruling answers its own question"
# Each conversation replies to a gate of its own on the anchor, under a key that
# names it, and its ruling answers that gate alone.
fresh; bead tk-anc; setm tk-anc merge_result pull_request_pending
gate tk-ga conversation.tk-ca; edge tk-anc blocks tk-ga
gate tk-gb conversation.tk-cb; edge tk-anc blocks tk-gb
conv tk-ca tk-anc; edge tk-ca replies-to tk-ga
conv tk-cb tk-anc; edge tk-cb replies-to tk-gb
run_signoff --conversation tk-ca --outcome "the retry stays" --ruled yes --ruling "keep the retry" --no-wait --no-rework
eq "$RC" 0 "(TWO-CONV) the first conversation's sign-off exits 0"
eq "$(field tk-ga status)/$(field tk-gb status)" "closed/open" "(TWO-CONV) …resolving its own gate and leaving the other conversation's open"
eq "$(merge_held tk-anc)" held "(TWO-CONV) …so the merge stays held for the second decision"
run_signoff --conversation tk-cb --outcome "the docs ship first" --ruled yes --ruling "ship the docs first" --no-wait --no-rework
eq "$RC" 0 "(TWO-CONV) the second conversation's sign-off exits 0"
eq "$(field tk-gb close_reason)" "ruled: ship the docs first" "(TWO-CONV) …answering its own gate with its own ruling"
eq "$(merge_held tk-anc)" released "(TWO-CONV) …and only then is the merge released"

echo "# a ruling that the PR will not land retires it before any gate releases the merge"
open_pr
run_signoff --conversation tk-conv --outcome x "${RETIRED[@]}" --retire duplicate
eq "$RC" 2 "(RETIRE-USAGE) --retire duplicate without --successor exits 2"
run_signoff --conversation tk-conv --outcome x "${RETIRED[@]}" --retire abandoned
eq "$RC" 2 "(RETIRE-USAGE) --retire with a kind bead-rehome does not take exits 2"
run_signoff --conversation tk-conv --outcome x "${RETIRED[@]}" --rework --retire not-needed
eq "$RC" 2 "(RETIRE-USAGE) --rework beside --retire exits 2"
run_signoff --conversation tk-conv --outcome x "${RETIRED[@]}" --no-rework --successor tk-new
eq "$RC" 2 "(RETIRE-USAGE) --successor without --retire exits 2"
run_signoff --conversation tk-conv --outcome x --retire not-needed
eq "$RC" 2 "(RETIRE-USAGE) --retire without a ruling exits 2"
eq "$(writes)" 0 "(RETIRE-USAGE) …and nothing is written"
eq "$(merge_held tk-anc)" held "(RETIRE) the conversation's gate holds the open PR's merge before the ruling"
RETIRE_FAIL=1 run_signoff --conversation tk-conv --outcome "retired" "${RETIRED[@]}" --retire not-needed
eq "$RC" 1 "(RETIRE-FAIL) a retirement that leaves the PR open exits 1"
has "$OUT" "RETIREMENT NOT COMPLETE on tk-anc" "(RETIRE-FAIL) …saying so"
has "$OUT" "NOT SIGNED OFF" "(RETIRE-FAIL) …and that the sign-off is not to be posted"
hasnt "$(calls)" "gctk bead takeaway" "(RETIRE-FAIL) …with no headline written"
eq "$(field tk-rev status)" "open" "(RETIRE-FAIL) …no gate resolved"
eq "$(merge_held tk-anc)" held "(RETIRE-FAIL) …so the real finalize gate still holds the open PR's merge"
eq "$(field tk-conv status)" "in_progress" "(RETIRE-FAIL) …and the conversation stays open for the re-run"
: > "$CALLS"
run_signoff --conversation tk-conv --outcome "retired: the work moved" "${RETIRED[@]}" --retire not-needed
eq "$RC" 0 "(RETIRE) the re-run's --retire exits 0"
has "$(calls)" "pr-dispose --anchor tk-anc --successor tk-conv --kind not-needed --note the work moved to the new design" "(RETIRE) the PR is retired as not-needed, with the conversation as the evidence and the ruling as the note"
has "$(nth_write 1)" "pr-dispose" "(RETIRE) …before every other write"
case "$(calls)" in
  *"pr-dispose"*"gate resolve tk-rev"*) ok "(RETIRE) …so the PR is closed before the gate that held its merge is resolved" ;;
  *) bad "(RETIRE) the gate was resolved before the PR was retired: $(calls)" ;;
esac
eq "$(merge_held tk-anc)" released "(RETIRE) the gate releases the merge only after the PR is closed"
eq "$(field tk-conv status)" "closed" "(RETIRE) the conversation is closed"
eq "$(acts tk-conv)" "Retired the PR of tk-anc.|Ruled: the work moved to the new design" "(RETIRE) …and the conversation records the PR it retired, then the ruling"
# The same sign-off run again once the retirement is consummated, closing the
# anchor: nothing is disposed again, and the conversation keeps the action the
# first attempt recorded.
setf tk-anc status closed; edge tk-anc supersedes tk-conv
: > "$CALLS"
run_signoff --conversation tk-conv --outcome "retired: the work moved" "${RETIRED[@]}" --retire not-needed
eq "$RC" 0 "(RETIRE-RETRY) the same sign-off, run again once the retirement has closed the PR, exits 0"
has "$OUT" "tk-anc, the PR an earlier attempt of this ruling recorded for its --retire, reads closed" "(RETIRE-RETRY) …finding the PR closed"
hasnt "$(calls)" "pr-dispose" "(RETIRE-RETRY) …disposing nothing again"
hasnt "$(calls)" "bd comment " "(RETIRE-RETRY) …recording no action again"
eq "$(acts tk-conv)" "Retired the PR of tk-anc.|Ruled: the work moved to the new design" "(RETIRE-RETRY) …so the conversation still lists the retirement among its actions"
open_pr
run_signoff --conversation tk-conv --outcome "retired: a duplicate" "${RETIRED[@]}" --retire duplicate --successor tk-new
eq "$RC" 0 "(RETIRE-SUCCESSOR) --retire duplicate --successor exits 0"
has "$(calls)" "pr-dispose --anchor tk-anc --successor tk-new --kind duplicate" "(RETIRE-SUCCESSOR) …naming the bead that carries the work as the successor"

echo "# a ruling on a turn that does not sign off: the gates it names, after what it does to the PR"
acceptance; gate tk-two later-question; edge tk-anc blocks tk-two; edge tk-conv replies-to tk-two
run_signoff --conversation tk-conv --answer tk-rec "${ANSWERED[@]}"
eq "$RC" 2 "(ANSWER-USAGE) --answer on a gate the conversation does not reply to exits 2"
run_signoff --conversation tk-conv --answer tk-rev --outcome x
eq "$RC" 2 "(ANSWER-USAGE) --answer without --ruling exits 2"
run_signoff --conversation tk-conv --answer tk-rev "${ANSWERED[@]}" --ruled no
eq "$RC" 2 "(ANSWER-USAGE) --answer beside --ruled no exits 2"
run_signoff --conversation tk-conv --answer tk-rev "${ANSWERED[@]}" --leave tk-two
eq "$RC" 2 "(ANSWER-USAGE) --answer beside --leave exits 2"
eq "$(writes)" 0 "(ANSWER-USAGE) …and nothing is written"
run_signoff --conversation tk-conv --answer tk-rev "${ANSWERED[@]}"
eq "$RC" 0 "(ANSWER) an answer on a turn that does not sign off exits 0"
eq "$(field tk-rev status)/$(field tk-rev close_reason)" "closed/ruled: fix the retry before the merge" "(ANSWER) the gate it names is resolved with ruled: <ruling>"
eq "$(field tk-two status)" "open" "(ANSWER) the other gate the conversation replies to stays open"
eq "$(field tk-conv status)/$(field tk-conv assignee)" "in_progress/gc-toolkit/gc-toolkit.tk-conv" "(ANSWER) the conversation stays open under its sitting"
eq "$(headline tk-anc)" "ruled on the review; the rollout is still open" "(ANSWER) the headline is written"
case "$(calls)" in
  *"gctk bead takeaway"*"gate resolve tk-rev"*) ok "(ANSWER) …before the gate" ;;
  *) bad "(ANSWER) the gate was resolved before the headline: $(calls)" ;;
esac
hasnt "$(calls)" "bd close" "(ANSWER) nothing is closed"
hasnt "$(calls)" "pr-sitting-comment" "(ANSWER) …and the comment, which shows an open visit no actions, is left for the sign-off"
eq "$(acts tk-conv)" "Ruled: fix the retry before the merge" "(ANSWER) the ruling is recorded among the visit's actions"
has "$OUT" "ANSWERED tk-rev for conversation tk-conv on tk-anc" "(ANSWER) the answer is reported"
run_signoff --conversation tk-conv --outcome "settled" "${RULED[@]}"
eq "$RC" 0 "(ANSWER) the sign-off that follows exits 0"
has "$OUT" "gate tk-rev was already cleared before this sign-off" "(ANSWER) …reading the answered gate as already cleared"
eq "$(field tk-two status)/$(field tk-conv status)" "closed/closed" "(ANSWER) …and answering the gate left open before it closes the conversation"
# A routed, armed subject whose only blocker is the sitting's gate, and a
# ruling on a turn that does not sign off that sends it to another pool. The
# hold kept the old route and arm and the writer leaves them, so its answer
# alone would release the subject to the old pool. The continue step withdraws
# both first, with its own block from skills/converse-continue/SKILL.md.
routed_hold() {
    fresh; bead tk-anc; setm tk-anc gc.routed_to rig-a/old-pool; setm tk-anc gc.dispatch_when_ready rig-a/old-pool
    gate tk-rev conversation.tk-conv; edge tk-anc blocks tk-rev
    conv tk-conv tk-anc; edge tk-conv replies-to tk-rev
}
routed_hold
run_signoff --conversation tk-conv --answer tk-rev "${ANSWERED[@]}"
eq "$RC/$(field tk-rev status)/$(meta tk-anc gc.routed_to)" "0/closed/rig-a/old-pool" \
    "(ANSWER-ROUTE) the writer answers a routed subject's last gate and leaves its route, so the sitting withdraws it first"
awk '/^```bash[ \t]*$/ { inb = 1; buf = ""; hit = 0; next }
     inb && /^```[ \t]*$/ { if (hit) { printf "%s", buf; exit } inb = 0; next }
     inb { buf = buf $0 "\n"; if (index($0, "carries no arm and no pool route\"")) hit = 1 }' \
    "$HERE/../../skills/converse-settle/SKILL.md" | sed 's#<[^>]*>#x#g' > "$TMP/withdraw.sh"
[ -s "$TMP/withdraw.sh" ] && ok "(ANSWER-ROUTE) the settle skill's withdrawal is found" \
    || bad "(ANSWER-ROUTE) the settle skill's withdrawal is found"
routed_hold
set +e
WOUT="$(cd "$TMP/cwd" && CONV="$S" SUBJECT=tk-anc CONVERSATION=tk-conv bash "$TMP/withdraw.sh" 2>&1)"; WRC=$?
set -e
eq "$WRC" 0 "(ANSWER-ROUTE) the settle skill's withdrawal exits 0"
has "$WOUT" "tk-anc carries no arm and no pool route" "(ANSWER-ROUTE) …and says neither is left"
run_signoff --conversation tk-conv --answer tk-rev "${ANSWERED[@]}"
eq "$RC/$(field tk-rev status)/$(field tk-conv status)" "0/closed/in_progress" "(ANSWER-ROUTE) the answer that follows resolves the gate and leaves the conversation open"
eq "$(meta tk-anc gc.routed_to)/$(meta tk-anc gc.dispatch_when_ready)" "/" "(ANSWER-ROUTE) …with no old route or arm left to release the subject to"
open_pr
run_signoff --conversation tk-conv --answer tk-rev "${ANSWERED[@]}"
eq "$RC" 2 "(ANSWER-OPEN-PR) an answer on an open PR that says nothing of the PR exits 2"
eq "$(writes)" 0 "(ANSWER-OPEN-PR) …writing nothing"
eq "$(merge_held tk-anc)" held "(ANSWER-OPEN-PR) …so the gate still holds the merge"
REWORK_FAIL=1 run_signoff --conversation tk-conv --answer tk-rev "${ANSWERED[@]}" --rework
eq "$RC" 1 "(ANSWER-REWORK-FAIL) an answer whose rework does not file exits 1"
has "$OUT" "REWORK NOT COMPLETE on tk-anc" "(ANSWER-REWORK-FAIL) …saying so"
has "$OUT" "NOT ANSWERED" "(ANSWER-REWORK-FAIL) …and that the ruling is not carried out"
eq "$(field tk-rev status)" "open" "(ANSWER-REWORK-FAIL) …leaving the gate open"
eq "$(merge_held tk-anc)" held "(ANSWER-REWORK-FAIL) …so the real finalize gate still holds the merge"
: > "$CALLS"
run_signoff --conversation tk-conv --answer tk-rev "${ANSWERED[@]}" --rework
eq "$RC" 0 "(ANSWER-REWORK) the re-run, whose rework files, exits 0"
case "$(calls)" in
  *"converse-rework --anchor tk-anc --ruling-bead tk-conv --ruling fix the retry before the merge"*"gate resolve tk-rev"*) ok "(ANSWER-REWORK) the rework is filed before the gate is resolved" ;;
  *) bad "(ANSWER-REWORK) the gate was resolved before the rework was filed: $(calls)" ;;
esac
eq "$(merge_held tk-anc)" released "(ANSWER-REWORK) …and only then does the gate release the merge"
eq "$(field tk-conv status)" "in_progress" "(ANSWER-REWORK) the conversation stays open"
open_pr
RETIRE_FAIL=1 run_signoff --conversation tk-conv --answer tk-rev --ruling "the work moved" --outcome "retired" --retire not-needed
eq "$RC" 1 "(ANSWER-RETIRE-FAIL) an answer whose retirement leaves the PR open exits 1"
eq "$(field tk-rev status)" "open" "(ANSWER-RETIRE-FAIL) …leaving the gate open"
eq "$(merge_held tk-anc)" held "(ANSWER-RETIRE-FAIL) …so the real finalize gate still holds the merge"
: > "$CALLS"
run_signoff --conversation tk-conv --answer tk-rev --ruling "the work moved" --outcome "retired" --retire not-needed
eq "$RC" 0 "(ANSWER-RETIRE) the re-run, whose retirement completes, exits 0"
case "$(calls)" in
  *"pr-dispose --anchor tk-anc --successor tk-conv --kind not-needed"*"gate resolve tk-rev"*) ok "(ANSWER-RETIRE) the PR is retired before the gate is resolved" ;;
  *) bad "(ANSWER-RETIRE) the gate was resolved before the PR was retired: $(calls)" ;;
esac
eq "$(merge_held tk-anc)" released "(ANSWER-RETIRE) …and only then does the gate release the merge"

echo "# a review whose subject is an open PR answers a landed Delivery's gate first"
# The epic review answers each landed Delivery's gate before the Delivery
# closes, and leaves the gate on the work that waited for its ruling to the
# sign-off. When that work, the subject, is an open PR, every call reaches it,
# so each call under the review's ruling gives the PR's answer, the same each
# time: the first carries out a rework or a retirement, and the later ones act
# on the PR it recorded. A close that retires the PR answers the subject's gate
# on a call of its own before the epic closes, and the sign-off then finds the
# retired PR closed.
review_pr() {
    fresh; bead tk-epic epic; bead tk-anc; setm tk-anc merge_result pull_request_pending; setm tk-anc pr_number 52
    edge tk-anc parent-child tk-epic; gate tk-rev epic-review.tk-epic; edge tk-anc blocks tk-rev
    bead tk-dl epic; edge tk-dl parent-child tk-epic; gate tk-dg epic-review.tk-dl; edge tk-dl blocks tk-dg
    conv tk-conv tk-anc; edge tk-conv replies-to tk-rev; edge tk-conv replies-to tk-dg
}
REVIEWED=(--ruling "continue: PR #52 sits inside the boundaries" --outcome "the epic continues" --no-wait)
review_pr
run_signoff --conversation tk-conv --answer tk-dg "${REVIEWED[@]}"
eq "$RC" 2 "(REVIEW-PR) a landed Delivery's gate answered with nothing said of the subject's open PR exits 2"
eq "$(writes)" 0 "(REVIEW-PR) …writing nothing, so the Delivery's gate still holds its close"
run_signoff --conversation tk-conv --answer tk-dg "${REVIEWED[@]}" --no-rework
eq "$RC/$(field tk-dg status)/$(field tk-rev status)" "0/closed/open" "(REVIEW-PR) with the PR's answer, the call resolves the Delivery's gate and leaves the subject's"
eq "$(merge_held tk-anc)" held "(REVIEW-PR) …so the subject's gate still holds its merge"
run_signoff --conversation tk-conv --ruled yes "${REVIEWED[@]}" --no-rework
eq "$RC/$(field tk-rev status)/$(field tk-conv status)" "0/closed/closed" "(REVIEW-PR) the sign-off under the same ruling and answer resolves the subject's gate last"
has "$OUT" "gate tk-dg was already cleared before this sign-off" "(REVIEW-PR) …reading the Delivery's gate as answered"
eq "$(merge_held tk-anc)" released "(REVIEW-PR) …and only then is the merge released"
review_pr
run_signoff --conversation tk-conv --answer tk-dg "${REVIEWED[@]}" --rework
eq "$RC/$(field tk-dg status)/$(field tk-rev status)" "0/closed/open" "(REVIEW-PR-REWORK) the first call files the subject's rework and resolves only the Delivery's gate"
has "$(calls)" "converse-rework --anchor tk-anc --ruling-bead tk-conv" "(REVIEW-PR-REWORK) …the rework acting on the subject's PR"
run_signoff --conversation tk-conv --ruled yes "${REVIEWED[@]}" --rework
eq "$RC/$(field tk-rev status)" "0/closed" "(REVIEW-PR-REWORK) the sign-off resolves the subject's gate"
has "$OUT" "an earlier attempt of this ruling recorded tk-anc as the PR its --rework acts on" "(REVIEW-PR-REWORK) …acting on the PR the first call recorded"
CLOSED=(--ruling "close: the hypothesis held, and PR #52 is not needed" --outcome "the epic is closed" --no-wait --retire not-needed)
review_pr
run_signoff --conversation tk-conv --answer tk-dg "${CLOSED[@]}"
eq "$RC/$(field tk-dg status)/$(field tk-rev status)" "0/closed/open" "(REVIEW-PR-RETIRE) the first call retires the subject's PR and resolves only the Delivery's gate"
case "$(calls)" in
  *"pr-dispose --anchor tk-anc --successor tk-conv --kind not-needed"*"gate resolve tk-dg"*) ok "(REVIEW-PR-RETIRE) …retiring the PR before the gate is resolved" ;;
  *) bad "(REVIEW-PR-RETIRE) the gate was resolved before the PR was retired: $(calls)" ;;
esac
run_signoff --conversation tk-conv --answer tk-rev "${CLOSED[@]}"
eq "$RC/$(field tk-rev status)" "0/closed" "(REVIEW-PR-RETIRE) the close's own call on the subject's gate, under the same ruling, resolves it"
has "$OUT" "an earlier attempt of this ruling recorded tk-anc as the PR its --retire acts on" "(REVIEW-PR-RETIRE) …acting on the PR the first call retired"
setf tk-anc status closed; edge tk-anc supersedes tk-conv
: > "$CALLS"
run_signoff --conversation tk-conv --ruled yes "${CLOSED[@]}"
eq "$RC/$(field tk-conv status)" "0/closed" "(REVIEW-PR-RETIRE) the sign-off exits 0 once the retired PR's bead has closed"
has "$OUT" "tk-anc, the PR an earlier attempt of this ruling recorded for its --retire, reads closed" "(REVIEW-PR-RETIRE) …finding the PR its ruling retired closed"
hasnt "$(calls)" "pr-dispose" "(REVIEW-PR-RETIRE) …and disposing nothing again"
# A PR in flight beside the subject is retired on a call of its own, under its
# own ruling. That call reaches the subject's open PR too and leaves it
# standing, so the writer adds the subject's Approve clause to its outcome.
review_pr; bead tk-pr3; setm tk-pr3 merge_result pull_request_pending; setm tk-pr3 pr_number 53
edge tk-pr3 parent-child tk-epic; gate tk-g3 epic-review.tk-pr3; edge tk-pr3 blocks tk-g3; edge tk-conv replies-to tk-g3
run_signoff --conversation tk-conv --answer tk-g3 --ruling "close: the hypothesis held; it retires PR #53 (tk-pr3)" \
    --pr-anchor tk-pr3 --retire not-needed --outcome "the epic is closed" --no-wait
eq "$RC/$(field tk-g3 status)/$(field tk-rev status)" "0/closed/open" "(REVIEW-PR-OTHER) another PR retired on its own call resolves only that PR's gate"
has "$(calls)" "pr-dispose --anchor tk-pr3 --successor tk-conv --kind not-needed" "(REVIEW-PR-OTHER) …retiring the PR it names"
has "$OUT" "the ruling leaves the branch of tk-anc as it stands" "(REVIEW-PR-OTHER) …and leaving the subject's PR standing"
eq "$(headline tk-anc)" "the epic is closed; PR #52 still needs your Approve on GitHub" "(REVIEW-PR-OTHER) …so the headline carries the subject's Approve clause after the outcome"

echo "# cut short: the conversation goes back to the operator's queue"
acceptance; run_signoff --conversation tk-conv --outcome "cut short: the rollout question is still owed" --ruled no
eq "$RC" 0 "(CUT-SHORT) a cut-short sign-off exits 0"
eq "$(headline tk-anc)" "cut short: the rollout question is still owed" "(CUT-SHORT) the headline is written"
eq "$(field tk-rev status)" "open" "(CUT-SHORT) the gate stays open and owed"
eq "$(bedges tk-conv replies-to)" "tk-rev" "(CUT-SHORT) …with its reply in place for the next sitting"
eq "$(field tk-conv assignee)/$(field tk-conv status)" "human/open" "(CUT-SHORT) the conversation is back in the operator's queue"
has "$(calls)" "bd update tk-conv --if-assignee gc-toolkit/gc-toolkit.tk-conv --if-status in_progress --assignee human --status open" "(CUT-SHORT) …by one write guarded on the sitting that held it and the status it read"
hasnt "$(calls)" "bd close" "(CUT-SHORT) …and nothing is closed"
hasnt "$(calls)" "pr-sitting-comment" "(CUT-SHORT) the visit's comment is left as it is, since the conversation is open"
hasnt "$(calls)" "bd comment " "(CUT-SHORT) …and no action is recorded"
# The guard misses when another writer reached the conversation first: model it
# by changing the conversation between the sign-off's read and its write. Another
# sitting taking it changes the holder. A dismiss closes it and keeps the
# holder, so only the status guard sees it.
export STUB_HOOK_AT="bd update tk-conv" STUB_HOOK="$TMP/before-update"
acceptance
STEAL_BEFORE_UPDATE=1 run_signoff --conversation tk-conv --outcome "cut short" --ruled no
eq "$RC" 1 "(CUT-SHORT-RACE) a hand-back whose guard misses exits 1"
eq "$(field tk-conv assignee)" "gc-toolkit/gc-toolkit.c-tk-conv" "(CUT-SHORT-RACE) …overwriting nothing"
acceptance
DISMISS_BEFORE_UPDATE=1 run_signoff --conversation tk-conv --outcome "cut short" --ruled no
eq "$RC" 0 "(CUT-SHORT-DISMISS) a dismiss that lands between the sign-off's read and its hand-back exits 0"
eq "$(field tk-conv status)/$(field tk-conv assignee)" "closed/gc-toolkit/gc-toolkit.tk-conv" "(CUT-SHORT-DISMISS) …and the dismissed conversation stays closed, not reopened into the operator's queue"
has "$OUT" "was closed while this sign-off ran" "(CUT-SHORT-DISMISS) …saying so"
hasnt "$(calls)" "pr-sitting-comment" "(CUT-SHORT-DISMISS) …leaving the comment the dismiss drew"
eq "$(field tk-rev status)" "open" "(CUT-SHORT-DISMISS) the gate stays open and owed"
acceptance
RETURN_BEFORE_UPDATE=1 run_signoff --conversation tk-conv --outcome "cut short" --ruled no
eq "$RC" 0 "(CUT-SHORT-RETURNED) a conversation another writer put back in the queue between the sign-off's read and its hand-back exits 0"
eq "$(field tk-conv assignee)/$(field tk-conv status)" "human/open" "(CUT-SHORT-RETURNED) …and stays in the operator's queue"
has "$OUT" "(back in the operator's queue)" "(CUT-SHORT-RETURNED) …which the sign-off reports"
STUB_HOOK_AT="" STUB_HOOK=""
# A conversation that already reads closed has ended: a dismiss or an earlier
# sign-off closed it, and bd's close kept its assignee, so the guarded hand-back
# would reopen it into the operator's queue.
acceptance; setf tk-conv status closed
run_signoff --conversation tk-conv --outcome "cut short" --ruled no
eq "$RC" 0 "(CUT-SHORT-CLOSED) a cut-short sign-off on a closed conversation exits 0"
eq "$(field tk-conv status)" "closed" "(CUT-SHORT-CLOSED) …and the conversation stays closed"
hasnt "$(calls)" "bd update tk-conv" "(CUT-SHORT-CLOSED) …with no hand-back written"
hasnt "$(calls)" "pr-sitting-comment" "(CUT-SHORT-CLOSED) …leaving the comment its closer drew"
eq "$(field tk-rev status)" "open" "(CUT-SHORT-CLOSED) the gate stays open and owed"

# recommend — tk-anc recommends mol-fix through its question tk-rec, which its
# asker filed under a key of its own, and the conversation took that question
# up.
recommend() {
    fresh; bead tk-anc; setm tk-anc gc.recommendation '{"sentence":"start the fix","formula":"mol-fix","gate":"tk-rec"}'
    gate tk-rec validate-close; edge tk-anc blocks tk-rec
    conv tk-conv tk-anc; edge tk-conv replies-to tk-rec
}
TAKE=(--ruled yes --ruling "take the reaction's mol-fix" --no-wait --accept)

echo "# a ruling that takes the recommendation hands its gate to Accept's writer"
recommend; run_signoff --conversation tk-conv --outcome "took the reaction's mol-fix" "${TAKE[@]}"
eq "$RC" 0 "(ACCEPT) a sign-off that takes the recommendation exits 0"
has "$(calls)" "gctk bead accept tk-rec --conversation tk-conv --reason take the reaction's mol-fix" "(ACCEPT) …running Accept's writer on the question it read, naming its own conversation"
has "$(cat "$ST/accept-reads" 2>/dev/null)" "read bead accept tk-anc --dry-run --answering tk-rec" "(ACCEPT) …after a read of what Accept would do once the ruling's answers land"
eq "$(sort -u "$ST/accept-scripts-dir" 2>/dev/null)" "$(dirname "$SCRIPT")" "(ACCEPT) …each with the sign-off's own scripts directory, where gctk finds the pack's scripts"
hasnt "$(calls)" "gate resolve tk-rec" "(ACCEPT) …and never resolving the recommendation's question itself"
eq "$(field tk-rec close_reason)" "ruled: accepted: start the fix accept:0123456789abcdef" "(ACCEPT) the question carries Accept's answer"
eq "$(meta tk-anc gc.recommendation)" "" "(ACCEPT) …and the recommendation is cleared"
eq "$(field tk-conv status)" "closed" "(ACCEPT) the conversation closes"
eq "$(bedges tk-conv replies-to)" "tk-rec" "(ACCEPT) …keeping its reply onto the gate it took up"
has "$OUT" "took the recommendation: started mol-fix at tk-anc, through Accept" "(ACCEPT) the take is reported"
eq "$(acts tk-conv)" "Ruled: take the reaction's mol-fix|Took the recommendation and started its work." "(ACCEPT) …and the conversation records the ruling, then the recommendation taken"
case "$(calls)" in
  *"gctk bead takeaway"*"gctk bead accept"*"bd close tk-conv"*) ok "(ACCEPT-ORDER) headline, then the acceptance, then the close" ;;
  *) bad "(ACCEPT-ORDER) the writes ran out of order: $(calls)" ;;
esac
TAKEN="$(calls)"
run_signoff --conversation tk-conv --outcome "took the reaction's mol-fix" "${TAKE[@]}"
eq "$RC" 0 "(ACCEPT-RERUN) a re-run of a sign-off that took the recommendation exits 0"
has "$OUT" "the recommendation was already taken" "(ACCEPT-RERUN) …finding it already taken"
eq "$(acts tk-conv)" "Ruled: take the reaction's mol-fix|Took the recommendation and started its work." "(ACCEPT-RERUN) …recording nothing again, so the conversation lists the take once"
eq "$(grep -c '^bd close' "$CALLS")" "$(printf '%s\n' "$TAKEN" | grep -c '^bd close')" "(ACCEPT-RERUN) …and closing nothing again"

echo "# the acceptance case in one sitting: the review gate first, then the recommendation"
recommend; gate tk-rev review-needs-you.tk-find; edge tk-anc blocks tk-rev; edge tk-conv replies-to tk-rev
run_signoff --conversation tk-conv --outcome "fix the retry; mol-fix is taken" "${TAKE[@]}"
eq "$RC" 0 "(ACCEPT-BESIDE) a ruling on both gates that takes the recommendation exits 0"
eq "$(field tk-rev close_reason)" "ruled: take the reaction's mol-fix" "(ACCEPT-BESIDE) the review gate is answered with the ruling"
case "$(calls)" in
  *"gate resolve tk-rev"*"gctk bead accept tk-rec"*) ok "(ACCEPT-BESIDE) …before Accept's writer runs, so no other gate holds the bead when it starts the formula" ;;
  *) bad "(ACCEPT-BESIDE) Accept ran before the review gate was answered: $(calls)" ;;
esac
eq "$(field tk-rec close_reason)" "ruled: accepted: start the fix accept:0123456789abcdef" "(ACCEPT-BESIDE) the recommendation's question carries Accept's answer"

echo "# --accept refusals before any write"
recommend; run_signoff --conversation tk-conv --outcome x --ruled no --accept
eq "$RC" 2 "(ACCEPT-USAGE) --accept without a ruling exits 2"
recommend; run_signoff --conversation tk-conv --outcome x "${TAKE[@]}" --leave tk-rec
eq "$RC" 2 "(ACCEPT-LEFT) --accept on a ruling that leaves the recommendation's question owed exits 2"
eq "$(writes)" 0 "(ACCEPT-LEFT) …writing nothing"
acceptance; setm tk-anc gc.recommendation '{"sentence":"start the fix","formula":"mol-fix","gate":"tk-rec"}'
run_signoff --conversation tk-conv --outcome x "${TAKE[@]}"
eq "$RC" 2 "(ACCEPT-NO-REPLY) --accept from a conversation that does not reply to the recommendation's question exits 2"
has "$OUT" "its question tk-rec, which this ruling does not answer" "(ACCEPT-NO-REPLY) …naming the question it must reply to"
eq "$(writes)" 0 "(ACCEPT-NO-REPLY) …writing nothing"
recommend; bunset tk-anc metadata.gc.recommendation
run_signoff --conversation tk-conv --outcome x "${TAKE[@]}"
eq "$RC" 2 "(ACCEPT-NONE) --accept on a subject that carries no recommendation exits 2"
eq "$(writes)" 0 "(ACCEPT-NONE) …writing nothing"
recommend; gate tk-rev review-needs-you.tk-find; edge tk-anc blocks tk-rev
run_signoff --conversation tk-conv --outcome x "${TAKE[@]}"
eq "$RC" 2 "(ACCEPT-WITHHELD) --accept while another human gate the ruling does not answer holds the subject exits 2"
has "$OUT" "tk-rev" "(ACCEPT-WITHHELD) …naming that gate"
eq "$(writes)" 0 "(ACCEPT-WITHHELD) …writing nothing"
eq "$(field tk-rec status)" "open" "(ACCEPT-WITHHELD) …so the recommendation's question stays open"
# epic_rec — an epic and its member each recommend a formula through a
# question of their own, and the epic's conversation took up the member's
# question alone. Accept on the epic answers the epic's question, never the
# member's.
epic_rec() {
    fresh; bead tk-epic epic; setm tk-epic gc.recommendation '{"sentence":"start the fix","formula":"mol-fix","gate":"tk-eg"}'
    gate tk-eg first-reaction; edge tk-epic blocks tk-eg
    bead tk-mem; edge tk-mem parent-child tk-epic; setm tk-mem gc.recommendation '{"sentence":"polish it","formula":"mol-polish","gate":"tk-mg"}'
    gate tk-mg first-reaction; edge tk-mem blocks tk-mg
    conv tk-conv tk-epic; edge tk-conv replies-to tk-mg
}
epic_rec; run_signoff --conversation tk-conv --answer tk-mg --ruling "take the member's mol-polish" --outcome x --no-wait --accept
eq "$RC" 2 "(ACCEPT-MEMBER) --accept on an answer to a member's question alone exits 2"
has "$OUT" "its question tk-eg, which this ruling does not answer" "(ACCEPT-MEMBER) …naming the epic's own question"
eq "$(writes)" 0 "(ACCEPT-MEMBER) …writing nothing"
eq "$(field tk-eg status)/$(field tk-mg status)" "open/open" "(ACCEPT-MEMBER) …so the epic's gate and the member's both stay open"
has "$(meta tk-epic gc.recommendation)" "tk-eg" "(ACCEPT-MEMBER) …and the epic's recommendation stands"
hasnt "$OUT" "ANSWERED" "(ACCEPT-MEMBER) …nor is the member's gate reported answered"
epic_rec; run_signoff --conversation tk-conv --outcome x "${TAKE[@]}"
eq "$RC" 2 "(ACCEPT-MEMBER) a sign-off that takes the recommendation from a member's gate alone exits 2"
eq "$(writes)" 0 "(ACCEPT-MEMBER) …writing nothing"
eq "$(field tk-eg status)" "open" "(ACCEPT-MEMBER) …and the epic's gate stays open"
# An Accept's answer on the member's question is the member's take, so a re-run's
# read of a take already made counts only a question that holds the subject.
epic_rec; bunset tk-epic metadata.gc.recommendation
setf tk-mg status closed; setf tk-mg close_reason "ruled: accepted: polish it accept:0123456789abcdef"
run_signoff --conversation tk-conv --answer tk-mg --ruling "take the member's mol-polish" --outcome x --no-wait --accept
eq "$RC/$(writes)" "2/0" "(ACCEPT-MEMBER-TAKEN) --accept on a subject with no recommendation, beside a member's question an Accept answered, exits 2, writing nothing"
has "$OUT" "tk-epic carries none" "(ACCEPT-MEMBER-TAKEN) …saying the subject carries no recommendation"
hasnt "$OUT" "already taken" "(ACCEPT-MEMBER-TAKEN) …and never reading the member's take as the subject's"
echo "# --accept on a turn that does not sign off"
recommend; run_signoff --conversation tk-conv --answer tk-rec --ruling "take the reaction's mol-fix" --outcome "mol-fix is taken; the rollout is still open" --no-wait --accept
eq "$RC" 0 "(ACCEPT-ANSWER) an --answer that takes the recommendation exits 0"
eq "$(meta tk-anc gc.recommendation)" "" "(ACCEPT-ANSWER) …taking it through Accept"
eq "$(field tk-conv status)" "in_progress" "(ACCEPT-ANSWER) …and the conversation stays open under its sitting"
has "$OUT" "ANSWERED tk-rec" "(ACCEPT-ANSWER) …saying which gate it answered"
echo "# a take Accept does not complete stops the sign-off, and an answer that reached the gate first stands"
recommend; ACCEPT_DOES=refuse run_signoff --conversation tk-conv --outcome "mol-fix is taken" "${TAKE[@]}"
eq "$RC" 1 "(ACCEPT-REFUSED) a take Accept refuses stops the sign-off"
has "$OUT" "holds its acceptance lock" "(ACCEPT-REFUSED) …showing why Accept refused"
has "$OUT" "the recommendation was not taken" "(ACCEPT-REFUSED) …and that nothing was taken"
has "$OUT" "NOT SIGNED OFF" "(ACCEPT-REFUSED) …saying not to post the sign-off"
eq "$(field tk-conv status)" "in_progress" "(ACCEPT-REFUSED) …and the conversation is not closed"
recommend; ACCEPT_DOES=asked run_signoff --conversation tk-conv --outcome "took the reaction's mol-fix" "${TAKE[@]}"
eq "$RC" 1 "(ACCEPT-ASKED-MEANWHILE) a take whose subject records another question's recommendation by the time Accept reads it stops the sign-off"
has "$OUT" "its recommendation answers the question tk-late, not tk-rec" "(ACCEPT-ASKED-MEANWHILE) …since Accept, named with the question the sign-off read, takes no other question's recommendation"
eq "$(field tk-rec status)/$(field tk-conv status)" "open/in_progress" "(ACCEPT-ASKED-MEANWHILE) …leaving the question owed and the conversation not closed"
recommend; ACCEPT_DOES=other run_signoff --conversation tk-conv --outcome "the reaction withdrew mol-fix" "${TAKE[@]}"
eq "$RC" 0 "(ACCEPT-FIRST) a take another answer beat to the gate exits 0"
has "$OUT" "another answer reached the recommendation's question first — tk-rec: \"moot: the asker withdrew its question\"" "(ACCEPT-FIRST) …reporting the answer that stands"
eq "$(field tk-conv status)" "closed" "(ACCEPT-FIRST) …and the conversation closes"
eq "$(acts tk-conv)" "Ruled: take the reaction's mol-fix" "(ACCEPT-FIRST) …and records the ruling alone, since the recommendation was not taken"
recommend; ACCEPT_DOES=taken run_signoff --conversation tk-conv --outcome "took the reaction's mol-fix" "${TAKE[@]}"
eq "$RC" 0 "(ACCEPT-TAKEN-MEANWHILE) a take the board's Accept made first exits 0"
has "$OUT" "the recommendation was already taken: an Accept answered tk-rec and cleared it" "(ACCEPT-TAKEN-MEANWHILE) …reading Accept's answer on the question"
eq "$(field tk-conv status)" "closed" "(ACCEPT-TAKEN-MEANWHILE) …and the conversation closes"
recommend; setm tk-anc gc.recommendation '{"sentence":"let the re-sling run once you answer","gate":"tk-rec"}'
run_signoff --conversation tk-conv --outcome "took the recommendation" "${TAKE[@]}"
eq "$RC" 0 "(ACCEPT-NO-FORMULA) a take of a recommendation that names no formula exits 0"
has "$OUT" "took the recommendation, through Accept" "(ACCEPT-NO-FORMULA) …reporting the take with nothing started"
eq "$(field tk-rec close_reason)" "ruled: accepted: let the re-sling run once you answer accept:0123456789abcdef" "(ACCEPT-NO-FORMULA) …and the question carries Accept's answer"
eq "$(acts tk-conv)" "Ruled: take the reaction's mol-fix|Took the recommendation." "(ACCEPT-NO-FORMULA) …and the conversation records the take"
recommend; DRY_FAIL=1 run_signoff --conversation tk-conv --outcome "took the reaction's mol-fix" "${TAKE[@]}"
eq "$RC/$(writes)" "1/0" "(ACCEPT-UNREAD) a recommendation that could not be read stops the sign-off before any write"
has "$OUT" "tk-anc's recommendation could not be read" "(ACCEPT-UNREAD) …saying so"
recommend; setf tk-rec status closed; setf tk-rec close_reason "moot: the asker withdrew its question"
run_signoff --conversation tk-conv --outcome "the asker withdrew mol-fix" "${TAKE[@]}"
eq "$RC" 0 "(ACCEPT-ANSWERED-BEFORE) a take whose question another answer closed before the sign-off exits 0"
has "$OUT" "another answer reached the recommendation's question first — tk-rec: \"moot: the asker withdrew its question\"" "(ACCEPT-ANSWERED-BEFORE) …reporting the answer that stands, as for one that reaches it while the sign-off runs"
eq "$(field tk-rec close_reason)" "moot: the asker withdrew its question" "(ACCEPT-ANSWERED-BEFORE) …leaving that answer as it was"
eq "$(field tk-conv status)" "closed" "(ACCEPT-ANSWERED-BEFORE) …and the conversation closes"
eq "$(acts tk-conv)" "Ruled: take the reaction's mol-fix" "(ACCEPT-ANSWERED-BEFORE) …recording the ruling alone"
recommend; ACCEPT_DOES=stuck run_signoff --conversation tk-conv --outcome "took the reaction's mol-fix" "${TAKE[@]}"
eq "$RC" 1 "(ACCEPT-UNFINISHED) a take Accept answered and left unfinished stops the sign-off"
has "$OUT" "its question tk-rec is closed" "(ACCEPT-UNFINISHED) …naming the question its answer closed"
eq "$(field tk-conv status)" "in_progress" "(ACCEPT-UNFINISHED) …and the conversation is not closed"
recommend; ACCEPT_DOES=stuck DRY_FAIL_LATER=1 run_signoff --conversation tk-conv --outcome "took the reaction's mol-fix" "${TAKE[@]}"
eq "$RC" 1 "(ACCEPT-UNFINISHED-UNREAD) a take Accept left unfinished whose recommendation does not read back stops the sign-off"
has "$OUT" "could not be read back to tell whether that acceptance finished" "(ACCEPT-UNFINISHED-UNREAD) …saying so, rather than reading the take as made"
hasnt "$OUT" "already taken" "(ACCEPT-UNFINISHED-UNREAD) …and never reporting the recommendation taken"
eq "$(field tk-conv status)" "in_progress" "(ACCEPT-UNFINISHED-UNREAD) …and the conversation is not closed"

echo "# --var hands Accept's writer a var the ruling settled for the dispatch"
recommend; run_signoff --conversation tk-conv --outcome "mol-fix is taken all-in-one" "${TAKE[@]}" --var design_gated=false
eq "$RC" 0 "(ACCEPT-VAR) a take that settles a var for the dispatch exits 0"
has "$(calls)" "gctk bead accept tk-rec --conversation tk-conv --reason take the reaction's mol-fix --var design_gated=false" "(ACCEPT-VAR) …passing it to Accept's writer"
run_signoff --conversation tk-conv --outcome "mol-fix is taken all-in-one" "${TAKE[@]}" --var design_gated=false
eq "$RC" 0 "(ACCEPT-VAR) a re-run once the dispatch is made exits 0"
has "$OUT" "keeps the vars it was made with, so the --var given here does not reach it" "(ACCEPT-VAR) …saying the dispatch already made keeps its own vars"
recommend; run_signoff --conversation tk-conv --outcome x --ruled yes --ruling "fix it" --no-wait --var design_gated=false
eq "$RC" 2 "(ACCEPT-VAR-ALONE) --var without --accept exits 2"
eq "$(writes)" 0 "(ACCEPT-VAR-ALONE) …writing nothing"
recommend; run_signoff --conversation tk-conv --outcome x "${TAKE[@]}" --var design_gated
eq "$RC" 2 "(ACCEPT-VAR-FORM) a --var that is not <key>=<value> exits 2"
eq "$(writes)" 0 "(ACCEPT-VAR-FORM) …writing nothing"

echo "# a ruling is not an approval: a PR it leaves standing with none says so"
# pr_at <anchor> <n> — the PR the anchor records. pr_status <anchor> <status> —
# the status gctk pr status reads for the PR the anchor owns; with none set, the
# stub reads needs-review. pr_conditions <anchor> <json> — the conditions that
# status carries; with none set, it carries no conditions key, as a status on
# the old record does, which does not say whether an approval stands.
pr_at() { setm "$1" pr_number "$2"; setm "$1" pr_url "https://github.com/acme/widgets/pull/$2"; }
pr_status() { printf '%s' "$2" > "$ST/status-$1"; }
pr_conditions() { printf '%s' "$2" > "$ST/conditions-$1"; }
# said <label> <owed|landed> — what a sign-off outcome "design approved" on PR #77
# wrote and printed: the Approve still owed, or nothing of it.
said() {
    if [ "$2" = owed ]; then
        eq "$(headline tk-anc)" "design approved; PR #77 still needs your Approve on GitHub" "$1 the headline says the Approve is owed"
        has "$OUT" "PR #77 still needs the operator's Approve review on GitHub" "$1 …and the sitting is told"
    else
        eq "$(headline tk-anc)" "design approved" "$1 the headline stays as given"
        hasnt "$OUT" "Approve" "$1 …and the sitting is told nothing about an Approve"
    fi
}
STAND=(--conversation tk-conv --outcome "design approved" "${RULED[@]}" --no-rework)

open_pr; pr_at tk-anc 77
run_signoff "${STAND[@]}"
eq "$RC" 0 "(APPROVE-OWED) a ruling that leaves a PR needing review standing signs off"
said "(APPROVE-OWED)" owed
eq "$(field tk-conv close_reason)" "design approved; PR #77 still needs your Approve on GitHub" "(APPROVE-OWED) the close reason says so"
eq "$(grep '^pr-sitting-comment' "$CALLS")" "pr-sitting-comment refresh --sitting tk-conv" "(APPROVE-OWED) …and the comment on the PR is drawn again from the conversation"
has "$OUT" "this ruling does not count as one" "(APPROVE-OWED) the sitting is told the ruling is not the approval"
has "$OUT" "link it: https://github.com/acme/widgets/pull/77" "(APPROVE-OWED) …with the PR's link"
hasnt "$OUT" "request for changes" "(APPROVE-OWED) …and with a status that carries no conditions, names no request for changes"
hasnt "$(grep '^bd comment' "$CALLS")" "Approve" "(APPROVE-OWED) the Approve is no act of the sign-off, so no action recorded on the conversation repeats it"
case "$OUT" in
  *"SIGNED OFF"*"PR #77 still needs the operator's Approve"*) ok "(APPROVE-OWED) …as the last thing it reads" ;;
  *) bad "(APPROVE-OWED) the tell does not follow SIGNED OFF: $OUT" ;;
esac
eq "$(field tk-rev status)" "closed" "(APPROVE-OWED) the ruling still answers the gate"
has "$(cat "$GCTK_CALLS")" "pr status tk-anc --json" "(APPROVE-OWED) the status is read for the PR's anchor"
eq "$(grep -E '^writes=[0-9]+ pr status ' "$GCTK_CALLS" | grep -cv '^writes=0 ' || true)" 0 "(APPROVE-OWED) …before the first write"
has "$(cat "$ST/timeout-args")" "-k 5 20 $GCTK_BIN pr status tk-anc --json" "(APPROVE-OWED) the read gives up after 20 seconds"
run_signoff "${STAND[@]}"
eq "$RC" 0 "(APPROVE-RERUN) a re-run exits 0"
said "(APPROVE-RERUN)" owed

open_pr; pr_at tk-anc 77
run_signoff --conversation tk-conv --outcome "design approved." "${RULED[@]}" --no-rework
said "(APPROVE-PERIOD)" owed

for _st in merging working needs-attention; do
    open_pr; pr_at tk-anc 77; pr_status tk-anc "$_st"
    run_signoff "${STAND[@]}"
    said "(APPROVE-NOT-OWED) a PR reading $_st asks for no Approve yet:" landed
    eq "$(field tk-conv close_reason)" "design approved" "(APPROVE-NOT-OWED) $_st: the close reason stays as given"
done

# A PR on the pending record is an open PR the ruling must answer for, and its
# status reads the same way.
for _rec in "pull_request_pending blocked" "pull_request_head_changed open"; do
    set -- $_rec
    open_pr; pr_at tk-anc 77; setm tk-anc merge_result "$1"; setf tk-anc status "$2"
    run_signoff --conversation tk-conv --outcome "design approved" "${RULED[@]}"
    eq "$RC" 2 "(APPROVE-RECORD) $1: a ruling that says nothing of the PR is refused"
    has "$OUT" "tk-anc is an open PR, so a ruling on it must say what it does to the PR" "(APPROVE-RECORD) $1: …saying why"
    eq "$(writes)" 0 "(APPROVE-RECORD) $1: …and writing nothing"
    run_signoff "${STAND[@]}"
    eq "$RC" 0 "(APPROVE-RECORD) $1: with --no-rework it signs off"
    said "(APPROVE-RECORD) $1:" owed
    open_pr; pr_at tk-anc 77; setm tk-anc merge_result "$1"; setf tk-anc status "$2"; pr_status tk-anc merging
    run_signoff "${STAND[@]}"
    said "(APPROVE-RECORD) $1, merging:" landed
done

# On the pending record the status carries the evaluator's conditions, which say
# whether an approval stands and name each account whose request for changes
# holds the PR. pending_pr <conditions> — PR #77 on the pending record, its
# status needs-review with those conditions. approval_owed and requested <login>
# are the conditions the evaluator writes for a missing approval and for
# <login>'s standing request.
pending_pr() {
    open_pr; pr_at tk-anc 77; setm tk-anc merge_result pull_request_pending; setf tk-anc status blocked
    pr_conditions tk-anc "$1"
}
approval_owed='{"kind":"approval","detail":"no approval stands from an account that can push to the repository"}'
requested() { printf '{"kind":"changes-requested","value":"%s","detail":"%s requests changes, and the request stands"}' "$1" "$1"; }
pending_pr '[]'; pr_status tk-anc merging
run_signoff "${STAND[@]}"
MERGING_WRITES=$(calls | untimed)
# vetoed <label> <login> — what a sign-off on PR #77 wrote and printed when its
# status names an approval standing beside <login>'s request for changes.
vetoed() {
    eq "$RC" 0 "$1 a ruling that leaves an approval beside a request for changes signs off"
    eq "$(headline tk-anc)" "design approved" "$1 no Approve is owed, so the headline stays as given"
    eq "$(field tk-conv close_reason)" "design approved" "$1 …and so does the close reason"
    hasnt "$(grep '^bd comment' "$CALLS")" "Approve" "$1 …and no action recorded on the conversation"
    hasnt "$OUT" "Approve" "$1 …and the sitting is told to ask for none"
    has "$OUT" "An approval stands on PR #77, and a request for changes from $2 holds its merge until $2 approves or the request is dismissed. This ruling does neither." "$1 …but names whose request holds the merge and what clears it"
    has "$OUT" "link it: https://github.com/acme/widgets/pull/77" "$1 …with the PR's link"
    eq "$(field tk-rev status)" "closed" "$1 the ruling still answers the gate"
    eq "$(calls | untimed)" "$MERGING_WRITES" "$1 …writing what a sign-off on a PR that asks for no Approve writes"
}
pending_pr "[$(requested maintainer)]"
run_signoff "${STAND[@]}"
vetoed "(APPROVE-VETO) the operator's approval beside another account's request:" maintainer
pending_pr "[$(requested operator)]"
run_signoff "${STAND[@]}"
vetoed "(APPROVE-VETO-MIRROR) the same when the request is the operator's and the approval another account's:" operator
pending_pr "[$(requested maintainer),$(requested reviewer)]"
run_signoff "${STAND[@]}"
eq "$(headline tk-anc)" "design approved" "(APPROVE-VETO-TWO) an approval beside two requests asks for no Approve"
has "$OUT" "An approval stands on PR #77, and a request for changes from maintainer holds its merge until maintainer approves or the request is dismissed. A request for changes from reviewer also holds it until reviewer approves or the request is dismissed. This ruling does neither." "(APPROVE-VETO-TWO) …and names each request that holds the merge"

pending_pr "[$approval_owed,$(requested operator)]"
run_signoff "${STAND[@]}"
said "(APPROVE-VETO-OWED) a request for changes with no approval beside it:" owed
has "$OUT" "A request for changes from operator also stands: the operator's Approve replaces it only if operator is their own account, and otherwise it holds the merge until operator approves or the request is dismissed." "(APPROVE-VETO-OWED) …and the sitting is told whose it is and what clears it"
hasnt "$OUT" "An approval stands" "(APPROVE-VETO-OWED) …and not that an approval stands"
pending_pr "[$approval_owed]"
run_signoff "${STAND[@]}"
said "(APPROVE-PENDING-OWED) a status whose conditions name only a missing approval:" owed
hasnt "$OUT" "request for changes" "(APPROVE-PENDING-OWED) …names no request for changes"
pending_pr '[]'
run_signoff "${STAND[@]}"
said "(APPROVE-PENDING-UNNAMED) a needs-review status whose conditions name nothing that holds it still asks:" owed
hasnt "$OUT" "An approval stands" "(APPROVE-PENDING-UNNAMED) …and does not say an approval stands"

open_pr; pr_at tk-anc 77
GCTK_DOWN=1 run_signoff "${STAND[@]}"
eq "$RC" 0 "(APPROVE-UNREAD) a status that does not read does not stop the sign-off"
eq "$(headline tk-anc)" "design approved; PR #77 still needs your Approve on GitHub" "(APPROVE-UNREAD) …and the PR counts as needing one"
has "$OUT" "The status of PR #77 could not be read" "(APPROVE-UNREAD) …and the sitting is told it did not read"
has "$OUT" "link it: https://github.com/acme/widgets/pull/77" "(APPROVE-UNREAD) …with the PR's link"
eq "$(field tk-conv status)" "closed" "(APPROVE-UNREAD) …and the conversation closes"
open_pr; pr_at tk-anc 77; pr_status tk-anc merging
GCTK_BIN="$TMP/no-gctk" run_signoff "${STAND[@]}"
eq "$RC" 1 "(APPROVE-UNREAD) with no gctk binary, which writes the headline, the sign-off stops"
has "$OUT" "no gctk binary at '$TMP/no-gctk'" "(APPROVE-UNREAD) …naming the binary it looked for"
hasnt "$(calls)" "gate resolve" "(APPROVE-UNREAD) …before any gate is resolved"
open_pr; pr_at tk-anc 77; pr_status tk-anc ""
run_signoff "${STAND[@]}"
has "$OUT" "The status of PR #77 could not be read" "(APPROVE-UNREAD) …and an empty status is none"

open_pr; pr_at tk-anc 77; pr_status tk-anc merging
GCTK_STALL=1 run_signoff "${STAND[@]}"
eq "$RC" 0 "(APPROVE-STALL) a status read that runs out of time does not stop the sign-off"
has "$OUT" "The status of PR #77 could not be read" "(APPROVE-STALL) …and reads as a status that did not read"
eq "$(headline tk-anc)" "design approved; PR #77 still needs your Approve on GitHub" "(APPROVE-STALL) …so the PR counts as needing one"
eq "$(field tk-rev status)" "closed" "(APPROVE-STALL) …and the ruling answers the gate"

# A host with no timeout tool: PATH holds only links to what the sign-off and its
# stubs run, and neither timeout nor gtimeout among them.
mkdir -p "$TMP/no-timeout"
for _t in basename bash cat cut date dirname env grep head jq mkdir mktemp mv rm sed sort tail tr; do
    command -v "$_t" >/dev/null 2>&1 && ln -sf "$(command -v "$_t")" "$TMP/no-timeout/$_t"
done
ln -sf "$BIN/gc" "$TMP/no-timeout/gc"
ln -sf "$BIN/gh" "$TMP/no-timeout/gh"
open_pr; pr_at tk-anc 77; pr_status tk-anc merging
PATH="$TMP/no-timeout" run_signoff "${STAND[@]}"
eq "$RC" 0 "(APPROVE-NO-TIMEOUT) a host with no timeout tool still signs off"
hasnt "$(cat "$GCTK_CALLS")" "pr status" "(APPROVE-NO-TIMEOUT) …making no status read it could not bound"
has "$OUT" "The status of PR #77 could not be read" "(APPROVE-NO-TIMEOUT) …so the PR reads as one whose status did not read, a merging one included"
eq "$(headline tk-anc)" "design approved; PR #77 still needs your Approve on GitHub" "(APPROVE-NO-TIMEOUT) …and counts as needing one"
eq "$(field tk-rev status)" "closed" "(APPROVE-NO-TIMEOUT) …and the ruling answers the gate"
eq "$(field tk-conv status)" "closed" "(APPROVE-NO-TIMEOUT) …and the conversation closes"
ln -sf "$BIN/timeout" "$TMP/no-timeout/gtimeout"
open_pr; pr_at tk-anc 77; pr_status tk-anc merging
PATH="$TMP/no-timeout" run_signoff "${STAND[@]}"
said "(APPROVE-GTIMEOUT) a host with gtimeout alone reads through it:" landed

open_pr; pr_at tk-anc 77
STUB_HOOK_AT="show tk-anc" STUB_HOOK="$TMP/second-fails" run_signoff "${STAND[@]}"
eq "$RC" 1 "(APPROVE-ROW-UNREAD) a PR left standing whose row does not read stops the sign-off"
has "$OUT" "NOT SIGNED OFF" "(APPROVE-ROW-UNREAD) …saying not to post the sign-off"
eq "$(writes)" 0 "(APPROVE-ROW-UNREAD) …and writes nothing"

open_pr; setm tk-anc pr_url "https://github.com/acme/widgets/pull/78"
run_signoff "${STAND[@]}"
eq "$(headline tk-anc)" "design approved; PR #78 still needs your Approve on GitHub" "(APPROVE-URL-ONLY) a PR's number comes from its url when none is recorded"
open_pr; setm tk-anc existing_pr "https://github.com/acme/widgets/pull/79"
run_signoff "${STAND[@]}"
eq "$(headline tk-anc)" "design approved; PR #79 still needs your Approve on GitHub" "(APPROVE-URL-ONLY) …and its url from existing_pr when no pr_url is"
open_pr
run_signoff "${STAND[@]}"
eq "$RC" 0 "(APPROVE-NO-URL) an anchor that records no PR identity signs off"
eq "$(headline tk-anc)" "design approved; tk-anc's PR still needs your Approve on GitHub" "(APPROVE-NO-URL) …naming the PR by its anchor"
hasnt "$OUT" "link it" "(APPROVE-NO-URL) …with no link to give"
has "$(cat "$GCTK_CALLS")" "pr status tk-anc --json" "(APPROVE-NO-URL) …its status read by its anchor"

open_pr; pr_at tk-anc 77
run_signoff --conversation tk-conv --outcome "fix the retry" "${RULED[@]}" --rework
eq "$RC" 0 "(APPROVE-REWORK) --rework signs off"
eq "$(headline tk-anc)" "fix the retry" "(APPROVE-REWORK) …with the headline as given: the branch is changing, so no Approve is owed yet"
hasnt "$(cat "$GCTK_CALLS")" "pr status" "(APPROVE-REWORK) …and no status read"
open_pr; pr_at tk-anc 77
run_signoff --conversation tk-conv --outcome "it will not land" "${RETIRED[@]}" --retire not-needed
eq "$RC" 0 "(APPROVE-RETIRE) --retire signs off"
eq "$(headline tk-anc)" "it will not land" "(APPROVE-RETIRE) …with the headline as given"
hasnt "$(cat "$GCTK_CALLS")" "pr status" "(APPROVE-RETIRE) …and no status read"
acceptance; run_signoff --conversation tk-conv --outcome "settled" "${RULED[@]}" --no-rework
eq "$(headline tk-anc)" "settled" "(APPROVE-NO-PR) --no-rework where the ruling reaches no open PR says nothing of an Approve"
hasnt "$(cat "$GCTK_CALLS")" "pr status" "(APPROVE-NO-PR) …and reads no status"
open_pr; pr_at tk-anc 77
run_signoff --conversation tk-conv --outcome "not yet" --ruled no
eq "$RC" 0 "(APPROVE-CUT-SHORT) a sign-off cut short exits 0"
eq "$(headline tk-anc)" "not yet" "(APPROVE-CUT-SHORT) …and, with no ruling, says nothing of an Approve"
hasnt "$(cat "$GCTK_CALLS")" "pr status" "(APPROVE-CUT-SHORT) …and reads no status"

epic_pr; pr_at tk-mem 78
run_signoff --conversation tk-conv --outcome "the epic takes option B" "${RULED[@]}" --no-rework
eq "$(headline tk-epic)" "the epic takes option B; PR #78 still needs your Approve on GitHub" "(APPROVE-EPIC) the epic's headline names the member's PR"
has "$OUT" "PR #78 still needs the operator's Approve review on GitHub" "(APPROVE-EPIC) …and the sitting is told"
eq "$(headline tk-mem)" "" "(APPROVE-EPIC) …and the member carries no headline"

shared_pr; pr_at tk-anc 77; pr_at tk-pr2 78
run_signoff --conversation tk-conv --outcome "the approach stands" "${RULED[@]}" --no-rework
eq "$(headline tk-anc)" "the approach stands; 2 PRs still need your Approve on GitHub" "(APPROVE-TWO) two PRs left standing are counted in the headline"
eq "$(field tk-conv close_reason)" "the approach stands; 2 PRs still need your Approve on GitHub" "(APPROVE-TWO) …and the close reason"
eq "$(grep '^pr-sitting-comment' "$CALLS")" "pr-sitting-comment refresh --sitting tk-conv" "(APPROVE-TWO) …and the comment on the PR is drawn again from the conversation"
hasnt "$(grep '^bd comment' "$CALLS")" "Approve" "(APPROVE-TWO) …with no action recorded on the conversation naming them, since the lines the sitting passes on do"
has "$OUT" "PR #77 still needs the operator's Approve review" "(APPROVE-TWO) …and the sitting is told of the first"
has "$OUT" "link it: https://github.com/acme/widgets/pull/77" "(APPROVE-TWO) …with its link"
has "$OUT" "PR #78 still needs the operator's Approve review" "(APPROVE-TWO) …and of the second"
has "$OUT" "link it: https://github.com/acme/widgets/pull/78" "(APPROVE-TWO) …with its link"
shared_pr; pr_at tk-anc 77; pr_at tk-pr2 78; pr_status tk-anc merging
run_signoff --conversation tk-conv --outcome "the approach stands" "${RULED[@]}" --no-rework
eq "$(headline tk-anc)" "the approach stands; PR #78 still needs your Approve on GitHub" "(APPROVE-TWO) only the one needing review is named"
has "$OUT" "PR #78 still needs the operator's Approve review" "(APPROVE-TWO) …and the sitting is told of it"
hasnt "$OUT" "PR #77 still needs" "(APPROVE-TWO) …and not of the merging one"
shared_pr; pr_at tk-anc 77; pr_at tk-pr2 78
run_signoff --conversation tk-conv --outcome "fix the retry" "${RULED[@]}" --rework --pr-anchor tk-anc
eq "$(headline tk-anc)" "fix the retry; PR #78 still needs your Approve on GitHub" "(APPROVE-TWO) a PR reworked beside one left standing is not named"
shared_pr; pr_at tk-anc 77; pr_at tk-pr2 78; pr_status tk-anc needs-attention
run_signoff --conversation tk-conv --outcome "the approach stands" "${RULED[@]}" --no-rework
eq "$(headline tk-anc)" "the approach stands; PR #78 still needs your Approve on GitHub" "(APPROVE-TWO) a PR a person must clear first is not counted as owing one"
hasnt "$OUT" "PR #77 still needs" "(APPROVE-TWO) …and is not named"
has "$OUT" "PR #78 still needs the operator's Approve review" "(APPROVE-TWO) …beside the other PR's line"
shared_pr; pr_at tk-anc 77; pr_at tk-pr2 78; setm tk-anc merge_result pull_request_pending; setf tk-anc status blocked; pr_conditions tk-anc "[$(requested maintainer)]"
run_signoff --conversation tk-conv --outcome "the approach stands" "${RULED[@]}" --no-rework
eq "$(headline tk-anc)" "the approach stands; PR #78 still needs your Approve on GitHub" "(APPROVE-TWO) an approval beside a request for changes is not counted as owing one"
has "$OUT" "a request for changes from maintainer holds its merge" "(APPROVE-TWO) …and its line still prints"
has "$OUT" "PR #78 still needs the operator's Approve review" "(APPROVE-TWO) …beside the other PR's"

# many_prs <count> — a gate that releases the subject's PR and others up to
# <count>, numbered from #1000 in the order the sign-off finds them.
many_prs() {
    fresh; bead tk-anc; setm tk-anc merge_result pull_request_pending; pr_at tk-anc 1000
    gate tk-sg approach; edge tk-anc blocks tk-sg
    conv tk-conv tk-anc; edge tk-conv replies-to tk-sg
    _i=1
    while [ "$_i" -lt "$1" ]; do
        _b=$(printf 'tk-pr%02d' "$_i")
        bead "$_b"; setm "$_b" merge_result pull_request_pending; pr_at "$_b" "$((1000 + _i))"; edge "$_b" blocks tk-sg
        _i=$((_i + 1))
    done
}
# under_cap <label> <text> — within the cap gctk bead takeaway refuses past. The
# suite stubs that writer, so the number is read from the constant it applies.
TAKEAWAY_CAP=$(sed -n 's/^const TakeawayMax = \([0-9][0-9]*\).*/\1/p' "$HERE/../../services/gctk/internal/lifecycle/headline.go" | head -1)
under_cap() { [ "${#2}" -le "${TAKEAWAY_CAP:?}" ] && ok "$1" || bad "$1 (${#2} chars, the cap is $TAKEAWAY_CAP: $2)"; }
many_prs 12
run_signoff --conversation tk-conv --outcome x "${RULED[@]}" --no-rework
eq "$RC" 0 "(APPROVE-MANY) a ruling that leaves twelve unapproved PRs standing signs off"
eq "$(headline tk-anc)" "x; 12 PRs still need your Approve on GitHub" "(APPROVE-MANY) …counting them in the headline"
under_cap "(APPROVE-MANY) …which stays under the headline's cap" "$(headline tk-anc)"
eq "$(printf '%s\n' "$OUT" | grep -c "still needs the operator's Approve review")" 12 "(APPROVE-MANY) …and the sitting is told of each"
has "$OUT" "PR #1000 still needs the operator's Approve review" "(APPROVE-MANY) the sitting is told of the first"
has "$OUT" "PR #1011 still needs the operator's Approve review" "(APPROVE-MANY) …and of the last"
has "$OUT" "link it: https://github.com/acme/widgets/pull/1011" "(APPROVE-MANY) …with its link"
eq "$(field tk-sg status)" "closed" "(APPROVE-MANY) …and the ruling answers the gate"
many_prs 12
_FILL=$(printf 'o%.0s' $(seq 1 90))
run_signoff --conversation tk-conv --outcome "$_FILL" "${RULED[@]}" --no-rework
eq "$RC" 0 "(APPROVE-MANY) a shorter --outcome makes room whatever the count"
under_cap "(APPROVE-MANY) …and a 90-character one stays under the cap" "$(headline tk-anc)"

open_pr; pr_at tk-anc 77
TAKEAWAY_FAIL=1 run_signoff "${STAND[@]}"
eq "$RC" 1 "(APPROVE-CAP) a headline refused with the clause on it stops the sign-off"
has "$OUT" "after --outcome, which counts toward the cap" "(APPROVE-CAP) …saying a shorter --outcome makes room"
eq "$(field tk-rev status)" "open" "(APPROVE-CAP) …before any gate is resolved"
open_pr; pr_at tk-anc 77; pr_status tk-anc merging
TAKEAWAY_FAIL=1 run_signoff "${STAND[@]}"
hasnt "$OUT" "counts toward the cap" "(APPROVE-CAP) a headline with no clause on it says nothing of one"

open_pr; pr_at tk-anc 77
run_signoff --conversation tk-conv --answer tk-rev --ruling "design approved" --outcome "design approved" --no-rework
eq "$RC" 0 "(APPROVE-ANSWER) an answer that leaves the PR standing exits 0"
said "(APPROVE-ANSWER)" owed
eq "$(field tk-conv status)" "in_progress" "(APPROVE-ANSWER) …and the conversation stays open"

echo "# a sitting the operator asked to stay, in a rig's store, waits on one gate"
# The sitting runs its sign-off under the alias its conversation is assigned
# to, which gctk gate create files the stay's gate under.
export GC_ALIAS=gc-toolkit/gc-toolkit.tk-conv
# promised <id> <work> [<status> [<closed at> [<reason>]]] — a stay's gate on
# <work> that tk-conv waits on, as gctk gate create files it when the sitting
# sends that work itself.
promised() {
    brow "$1" "title=Back when $2's PR needs your review, or once $2 closes" issue_type=gate "status=${3:-open}" assignee= 'metadata:={}' \
        await_type=gctk:needs-review "await_id=$2"
    [ -z "${4:-}" ] || bset "$1" "closed_at=$4" "close_reason=${5:-}"
    edge tk-conv blocks "$1"
}
# filed — how many gctk gate create calls the call made.
filed() { grep -c '^gctk gate create ' "$CALLS" || true; }
STAYING=(--ruled yes --ruling "build the fix" --waiting-on tk-work --close-brief "$BRIEF" --stay "the dialog keeps what is typed")

# New work the sitting sent itself, and filed the stay's gate for, before it
# signs off. The stay keeps that gate. Its --waiting-on is the subject's wait
# alone, which arms the subject's closer as a sign-off does.
closer_case; promised tk-promise tk-work
run_signoff --conversation tk-conv --outcome "staying — waits on tk-work" "${STAYING[@]}"
eq "$RC" 0 "(STAY) a stay on the gate the sitting filed for the work it sent exits 0"
eq "$(field tk-g status)" "closed" "(STAY) …answering the gate, as a sign-off does"
eq "$(meta tk-sub gc.dispatch_when_ready_args)" "$CLOSER_ARGS" "(STAY) …arming the subject's validating closer on its --waiting-on, as a sign-off does"
eq "$(field tk-conv status)/$(field tk-conv assignee)" "open/gc-toolkit/gc-toolkit.tk-conv" "(STAY) …leaving the conversation open under its sitting"
eq "$(filed)" 0 "(STAY) …keeping that gate and filing none beside it"
hasnt "$(calls)" "bd dep add tk-conv" "(STAY) …writing no edge from the conversation onto the work or onto anything else"
has "$(field tk-conv notes)" "staying: the dialog keeps what is typed (waits on tk-promise)" "(STAY) …with the staying: line that names the gate, which the entry reads"
hasnt "$(calls)" "bd close tk-conv" "(STAY) …closing nothing"
hasnt "$(calls)" "pr-sitting-comment" "(STAY) …and drawing no PR comment as if it had closed"
has "$(acts tk-conv)" "Kept this conversation open, to come back once the work it stays for is ready for your review or has closed" "(STAY) the stay is one of the visit's actions"
has "$OUT" "STAYING conversation tk-conv on tk-sub under gc-toolkit/gc-toolkit.tk-conv: it waits on the gate tk-promise, which the landing order resolves once tk-work's PR reads needs-review or merging in its own right, or once tk-work closes" "(STAY) …and it says what it waits on, and when that comes back"
has "$OUT" "Run the entry now: it reads waiting while that gate is open, and returned once it has closed" "(STAY) …sending the sitting to its entry, which reads where the gate stands"
eq "$(nth_write 1)" "bd update tk-conv --append-notes staying: the dialog keeps what is typed" "(STAY-ORDER) the stay records itself before any other write, naming nothing yet"
case "$(calls)" in
  *"--append-notes staying: the dialog keeps what is typed"*"gate resolve tk-g"*"--append-notes staying: the dialog keeps what is typed (waits on tk-promise)"*"--status open"*) ok "(STAY-ORDER) …then the gate it answers, then the line that names its own gate, then the status" ;;
  *) bad "(STAY-ORDER) the writes ran out of order: $(calls)" ;;
esac
eq "$(field tk-conv notes | grep '^staying:' | tr '\n' '|')" "staying: the dialog keeps what is typed|staying: the dialog keeps what is typed (waits on tk-promise)|" "(STAY-LINES-TWO) …leaving the stay's two lines in its notes, the second newest"
run_signoff --conversation tk-conv --outcome "staying — waits on tk-work" "${STAYING[@]}"
eq "$RC" 0 "(STAY-RERUN) a re-run of the stay exits 0"
eq "$(field tk-conv notes | grep '^staying:' | tr '\n' '|')" "staying: the dialog keeps what is typed|staying: the dialog keeps what is typed (waits on tk-promise)|staying: the dialog keeps what is typed|staying: the dialog keeps what is typed (waits on tk-promise)|" "(STAY-RERUN) …recording the stay again and naming its gate again, since a line that names a gate can be an earlier stay's"
eq "$(field tk-conv status)/$(filed)" "open/0" "(STAY-RERUN) …the conversation still open, and no gate filed"
# The landing order has resolved the gate, the work has landed, and the
# deferred-dispatch pass has sent the closer the stay armed, before the return
# signs off.
setf tk-promise status closed; setf tk-work status closed; sent_closer
ARMS=$(grep -c '^deferred-dispatch arm' "$CALLS" || true)
run_signoff --conversation tk-conv --outcome "landed as agreed" --ruled yes --ruling "build the fix" --no-wait
eq "$RC" 0 "(STAY-RETURN) the return's sign-off, the stay's call less --stay with --no-wait for its waits and brief, exits 0"
eq "$(field tk-conv status)" "closed" "(STAY-RETURN) …closes the conversation"
eq "$(grep -c '^deferred-dispatch arm' "$CALLS")/$(meta tk-sub gc.dispatch_when_ready_args)" "$ARMS/" "(STAY-RETURN) …arming no second closer once the arm has sent the first"
eq "$(briefs tk-sub)" 1 "(STAY-RETURN) …and writes no second brief"
# Work that opens no PR is filed for the same way, and its gate resolves once
# it closes.
closer_case; bead tk-chore; promised tk-promise tk-chore
run_signoff --conversation tk-conv --outcome "staying — the cleanup runs" --ruled yes --ruling "run the cleanup" --no-wait --stay "the cleanup leaves the queue empty"
eq "$RC/$(filed)" "0/0" "(STAY-NO-PR) a stay on work that opens no PR, whose gate the sitting filed, exits 0 and files no gate"
has "$(field tk-conv notes)" "staying: the cleanup leaves the queue empty (waits on tk-promise)" "(STAY-NO-PR) …naming that gate"
eq "$(field tk-conv status)" "open" "(STAY-NO-PR) …with the conversation open"

# A call that sends nothing itself, on a conversation with no open gate, has
# nothing to come back for.
closer_case
run_signoff --conversation tk-conv --outcome x "${STAYING[@]}"
eq "$RC" 2 "(STAY-NO-GATE) a stay that sends nothing, on a conversation with no open gate, exits 2"
has "$OUT" "gctk gate create --type gctk:needs-review --await-id <work-bead-id> --blocks tk-conv" "(STAY-NO-GATE) …naming the command that files the gate, with its flags"
hasnt "$OUT" "is back: carry out its return" "(STAY-NO-GATE) …and saying no work is back"
eq "$(writes)" 0 "(STAY-NO-GATE) …and writes nothing"
run_signoff --conversation tk-conv --outcome x --ruled yes --ruling "build the fix" --no-wait --stay "x"
eq "$RC/$(writes)" "2/0" "(STAY-NOTHING) …and so is one with no wait at all, writing nothing"
has "$OUT" "this call sends none (--rework or --accept) while the conversation waits on no open gate" "(STAY-NOTHING) …saying it sends nothing and finds no gate"
# The gate the sitting filed can close before the stay, when the work is
# finished first. The work is then back, and the stay is refused for its return.
closer_case; promised tk-promise tk-work closed 2026-11-20T10:00:00Z "tk-work's PR reads needs-review in its own right at abc1234"
run_signoff --conversation tk-conv --outcome x "${STAYING[@]}"
eq "$RC" 2 "(STAY-BACK) a stay that sends nothing, whose gate the sitting filed has closed since, exits 2"
has "$OUT" "its gate tk-promise on tk-work has closed since the sitting filed it, with no stay waiting on it (tk-work's PR reads needs-review in its own right at abc1234)" "(STAY-BACK) …naming the gate, its work and why it closed"
has "$OUT" "so tk-work is back: carry out its return instead of staying" "(STAY-BACK) …and that the work is back"
eq "$(writes)" 0 "(STAY-BACK) …writing nothing"
# The conversation's own row can run past what a host lets a command's
# arguments hold, through a long description.
closer_case; promised tk-promise tk-work closed 2026-11-20T10:00:00Z "tk-work closed"
jq -c --rawfile d <(head -c 1100000 /dev/zero | tr '\0' x) 'map(if .id == "tk-conv" then .description = $d else . end)' "$STUB_STORE" >"$STUB_STORE.tmp" \
  && mv "$STUB_STORE.tmp" "$STUB_STORE"
run_signoff --conversation tk-conv --outcome x "${STAYING[@]}"
eq "$RC/$(writes)" "2/0" "(STAY-BACK-LONG) a stay whose conversation's row runs past the argument limit exits 2, writing nothing"
has "$OUT" "so tk-work is back: carry out its return instead of staying" "(STAY-BACK-LONG) …and still finds that the work is back"
# A gate an earlier stay named, or one that closed before the last hand-back,
# came back through a return already made, so no work is back.
closer_case; promised tk-promise tk-work closed 2026-11-20T10:00:00Z "tk-work closed"
setf tk-conv notes "staying: the dialog keeps what is typed (waits on tk-promise)
holding: rule on the follow-up"
run_signoff --conversation tk-conv --outcome x "${STAYING[@]}"
eq "$RC/$(writes)" "2/0" "(STAY-BACK-NAMED) a stay that sends nothing, whose only gate an earlier stay named, exits 2, writing nothing"
hasnt "$OUT" "is back: carry out its return" "(STAY-BACK-NAMED) …saying no work is back"
has "$OUT" "gctk gate create --type gctk:needs-review" "(STAY-BACK-NAMED) …and naming the command that files a gate"
closer_case; promised tk-promise tk-work closed 2026-11-20T10:00:00Z "tk-work closed"; setm tk-conv gc.handback_at 2026-11-21T10:00:00Z
run_signoff --conversation tk-conv --outcome x "${STAYING[@]}"
eq "$RC/$(writes)" "2/0" "(STAY-BACK-HANDED) …and so does one whose gate closed before the last hand-back"
hasnt "$OUT" "is back: carry out its return" "(STAY-BACK-HANDED) …saying no work is back"

# A ruling that sends the PR under discussion back: the stay files its gate on
# the PR's bead, after the ask and after the headline's edges and the gate
# answers, and the conversation waits on that gate and not on the ask.
open_pr; setm tk-anc pr_number 41
run_signoff --conversation tk-conv --outcome "staying — the retry is reworked" --ruled yes --ruling "fix the retry" --rework --no-wait --stay "the retry backs off"
eq "$RC" 0 "(STAY-REWORK) a stay on a ruling that sends the PR under discussion back exits 0"
has "$(calls)" "gctk gate create --type gctk:needs-review --await-id tk-anc --blocks tk-conv" "(STAY-REWORK) …filing its gate on the PR's bead"
eq "$(field tk-gate1 await_type)/$(field tk-gate1 await_id)" "gctk:needs-review/tk-anc" "(STAY-REWORK) …a gate of the stay's type on that PR"
hasnt "$(calls)" "bd dep add tk-conv" "(STAY-REWORK) …writing no edge onto the rework's ask"
has "$(field tk-conv notes)" "staying: the retry backs off (waits on tk-gate1)" "(STAY-REWORK) …its staying: line naming the gate"
eq "$(field tk-conv status)" "open" "(STAY-REWORK) …with the conversation open"
has "$OUT" "once tk-anc's PR reads needs-review or merging in its own right, or once tk-anc closes" "(STAY-REWORK) …saying the PR's own status brings it back"
case "$(calls)" in
  *"--append-notes staying: the retry backs off"*"converse-rework --anchor tk-anc"*"gctk bead takeaway tk-anc"*"gate resolve tk-rev"*"gctk gate create"*"(waits on tk-gate1)"*"--status open"*) ok "(STAY-REWORK-ORDER) …the ask first, then the headline's edges and the gate answers, then the stay's gate, its line and the status" ;;
  *) bad "(STAY-REWORK-ORDER) the writes ran out of order: $(calls)" ;;
esac
# The return of that stay, once the gate has resolved on the reworked PR,
# answers it with --no-rework in place of the stay's --rework.
setf tk-child status closed; setf tk-gate1 status closed
REWORKS=$(grep -c '^converse-rework ' "$CALLS" || true)
run_signoff --conversation tk-conv --outcome "landed as agreed" --ruled yes --ruling "fix the retry" --no-rework --no-wait
eq "$RC" 0 "(STAY-REWORK-RETURN) the return of a rework stay, its call less --stay with --no-rework in place of its --rework, exits 0"
has "$OUT" "the ruling leaves the branch of tk-anc as it stands" "(STAY-REWORK-RETURN) …leaving the reworked branch as it stands"
eq "$(grep -c '^converse-rework ' "$CALLS" || true)" "$REWORKS" "(STAY-REWORK-RETURN) …filing no second rework"
eq "$(field tk-conv status)" "closed" "(STAY-REWORK-RETURN) …and closing the conversation"
# On Gas Town's pending record the rework is an ask the PR's review run takes,
# and the gate still names the PR, never the ask.
open_pr; setm tk-anc merge_result pull_request_pending
REWORK_CHILD=tk-ask run_signoff --conversation tk-conv --outcome "staying — the retry is reworked" --ruled yes --ruling "fix the retry" --rework --check arch --no-wait --stay "the retry backs off"
eq "$RC" 0 "(STAY-REWORK-ASK) a stay on a ruling that sends a PR on the record back exits 0"
has "$(calls)" "converse-rework --anchor tk-anc --ruling-bead tk-conv --ruling fix the retry --check arch" "(STAY-REWORK-ASK) …passing the checks the ruling names"
has "$(calls)" "gctk gate create --type gctk:needs-review --await-id tk-anc --blocks tk-conv" "(STAY-REWORK-ASK) …filing its gate on the PR's bead"
hasnt "$(calls)" "bd dep add tk-conv tk-ask" "(STAY-REWORK-ASK) …and not waiting on the ask"
# A rework that waits on another PR files its ask with that wait first, so the
# gate's stall check reads it.
open_pr; setm tk-anc merge_result pull_request_pending; bead tk-pr2
REWORK_ASK=1 REWORK_CHILD=tk-ask run_signoff --conversation tk-conv --outcome "staying — sent back once #78 lands" --ruled yes --ruling "fix the retry once #78 lands" --rework --rework-waiting-on tk-pr2 --no-wait --stay "the retry backs off"
eq "$RC" 0 "(STAY-REWORK-WAITS) a stay on a rework that waits on another PR exits 0"
case "$(calls)" in
  *"converse-rework --anchor tk-anc --ruling-bead tk-conv --ruling fix the retry once #78 lands --waiting-on tk-pr2"*"gctk gate create --type gctk:needs-review --await-id tk-anc"*) ok "(STAY-REWORK-WAITS) …filing the gate only after the ask and its wait" ;;
  *) bad "(STAY-REWORK-WAITS) the gate was not filed after the ask and its wait: $(calls)" ;;
esac
run_signoff --conversation tk-conv --outcome "x" --ruled yes --ruling "fix the retry" --no-rework --check arch --no-wait
eq "$RC" 2 "(CHECK-NEEDS-REWORK) --check without --rework is refused"
# A ruling that sends the PR back once another PR lands names that PR's anchor
# as the rework's wait, which the writer passes on as the ask's own wait. It is
# no wait of the subject's, so the headline does not carry it.
open_pr; setm tk-anc merge_result pull_request_pending; bead tk-pr2
REWORK_CHILD=tk-ask run_signoff --conversation tk-conv --outcome "sent back once #78 lands" --ruled yes --ruling "fix the retry once #78 lands" --rework --check arch --rework-waiting-on tk-pr2 --no-wait
eq "$RC" 0 "(REWORK-WAITS) a ruling whose rework waits on another PR signs off, exit 0"
has "$(cat "$CALLS")" "converse-rework --anchor tk-anc --ruling-bead tk-conv --ruling fix the retry once #78 lands --check arch --waiting-on tk-pr2" "(REWORK-WAITS) …passing that PR's anchor on as the ask's wait"
TAKEAWAY=$(grep '^gctk bead takeaway tk-anc ' "$CALLS")
has "$TAKEAWAY" "--no-wait" "(REWORK-WAITS) …writing the subject's headline with the wait the sitting stated"
hasnt "$TAKEAWAY" "tk-pr2" "(REWORK-WAITS) …and without the bead the rework waits on"
open_pr; bead tk-pr2
run_signoff --conversation tk-conv --outcome "x" --ruled yes --ruling "fix the retry" --no-rework --rework-waiting-on tk-pr2 --no-wait
eq "$RC $(writes)" "2 0" "(REWORK-WAITS-NEEDS-REWORK) --rework-waiting-on without --rework is refused, with nothing written"
# An attempt that filed the ask and stopped before its headline leaves a re-run
# the ask, open, or closed once a run has worked it. A re-run that names a wait
# the ask does not carry stops with nothing written, and one whose ask carries
# it signs off.
open_pr; setm tk-anc merge_result pull_request_pending; bead tk-pr2
REWORK_CHILD=tk-ask TAKEAWAY_FAIL=1 run_signoff --conversation tk-conv --outcome "settled" "${RULED[@]}" --rework
: > "$CALLS"
REWORK_CHILD=tk-ask run_signoff --conversation tk-conv --outcome "settled" "${RULED[@]}" --rework --rework-waiting-on tk-pr2
eq "$RC $(writes)" "1 0" "(REWORK-WAITS-RERUN) a re-run naming a wait the open ask of its earlier attempt lacks stops, with nothing written"
has "$OUT" "tk-ask, the rework an earlier attempt of this ruling filed on tk-anc, is open and does not wait on tk-pr2" "(REWORK-WAITS-RERUN) …naming the ask and the wait it lacks"
setf tk-ask status closed; : > "$CALLS"
REWORK_CHILD=tk-ask run_signoff --conversation tk-conv --outcome "settled" "${RULED[@]}" --rework --rework-waiting-on tk-pr2
eq "$RC $(writes)" "1 0" "(REWORK-WAITS-RERUN) …and so does one whose ask has closed"
has "$OUT" "tk-ask, the rework an earlier attempt of this ruling filed on tk-anc, closed without waiting on tk-pr2" "(REWORK-WAITS-RERUN) …saying a run may have worked it before that work landed"
eq "$(field tk-conv status) $(merge_held tk-anc)" "in_progress held" "(REWORK-WAITS-RERUN) …leaving the conversation open and the merge held"
open_pr; setm tk-anc merge_result pull_request_pending; bead tk-pr2
REWORK_CHILD=tk-ask TAKEAWAY_FAIL=1 run_signoff --conversation tk-conv --outcome "settled" "${RULED[@]}" --rework --rework-waiting-on tk-pr2
setf tk-ask status closed
REWORK_CHILD=tk-ask run_signoff --conversation tk-conv --outcome "settled" "${RULED[@]}" --rework --rework-waiting-on tk-pr2
eq "$RC $(field tk-conv status)" "0 closed" "(REWORK-WAITS-RERUN) …while a re-run whose ask waited on that bead signs off"
has "$OUT" "tk-ask, the rework an earlier attempt of this ruling filed on tk-anc, has closed, so the rework has nothing left to do" "(REWORK-WAITS-RERUN) …taking the ask that ran as the ruling's rework"
# gctk review ask trims a wait's id, so the sign-off passes each wait on
# trimmed and compares the trimmed id with the ask's edges: a re-run that names
# the wait with the same spaces around it finds the ask that waits on it.
open_pr; setm tk-anc merge_result pull_request_pending; bead tk-pr2
REWORK_CHILD=tk-ask TAKEAWAY_FAIL=1 run_signoff --conversation tk-conv --outcome "settled" "${RULED[@]}" --rework --rework-waiting-on " tk-pr2 "
has "$(cat "$CALLS")" "--waiting-on tk-pr2" "(REWORK-WAITS-TRIM) a wait named with spaces around it is passed on trimmed"
REWORK_CHILD=tk-ask run_signoff --conversation tk-conv --outcome "settled" "${RULED[@]}" --rework --rework-waiting-on " tk-pr2 "
eq "$RC $(field tk-conv status)" "0 closed" "(REWORK-WAITS-TRIM) …and a re-run naming it the same way finds the ask that waits on it and signs off"
# A rework on a PR that cannot move until something the conversation holds has
# landed: the verb refuses the gate once the ask is filed, so the stay stops
# short with the rework sent, and the same call, run again once that is
# settled, files the gate and stays.
open_pr
GATE_REFUSE="tk-anc waits on tk-conv through tk-piece, so it cannot move until something tk-conv holds has landed; settle that first, then promise tk-anc" \
    run_signoff --conversation tk-conv --outcome "staying — the retry is reworked" --ruled yes --ruling "fix the retry" --rework --no-wait --stay "the retry backs off"
eq "$RC" 1 "(STAY-STALL) a stay whose gate the verb refuses after the send exits 1"
has "$OUT" "it cannot move until something tk-conv holds has landed" "(STAY-STALL) …passing on the verb's reason"
has "$OUT" "once what that message names is settled, the same call files the gate and stays" "(STAY-STALL) …and saying the same call finishes the stay"
has "$(calls)" "converse-rework --anchor tk-anc --ruling-bead tk-conv" "(STAY-STALL) …with the rework sent"
eq "$(field tk-conv notes | grep -E '^(holding|staying):' | tail -n 1)" "staying: the retry backs off" "(STAY-STALL) …its first line newest, which the entry reads as a stay that stopped short"
eq "$(field tk-conv status)" "in_progress" "(STAY-STALL) …and the conversation still claimed"
REWORKS=$(grep -c '^converse-rework ' "$CALLS" || true)
run_signoff --conversation tk-conv --outcome "staying — the retry is reworked" --ruled yes --ruling "fix the retry" --rework --no-wait --stay "the retry backs off"
eq "$RC" 0 "(STAY-STALL) the same call, run once that is settled, exits 0"
has "$(field tk-conv notes)" "staying: the retry backs off (waits on tk-gate1)" "(STAY-STALL) …naming the gate it filed"
eq "$(field tk-conv notes | grep -c '^staying: the retry backs off$')" 1 "(STAY-STALL) …keeping the first line the stopped call wrote"
eq "$(field tk-conv status)" "open" "(STAY-STALL) …and leaving the conversation open"
# The sitting can file the gate for new work before a ruling that also sends
# the PR back: the stay keeps that gate, and the PR, held from engage, brings
# no return of its own.
open_pr; bead tk-new; promised tk-promise tk-new
run_signoff --conversation tk-conv --outcome "staying — waits on the new work" --ruled yes --ruling "fix the retry and build the follow-up" --rework --no-wait --stay "the follow-up lands the parser"
eq "$RC/$(filed)" "0/0" "(STAY-REWORK-KEEP) a rework stay on a conversation whose gate the sitting filed for new work exits 0, filing no gate"
has "$(field tk-conv notes)" "(waits on tk-promise)" "(STAY-REWORK-KEEP) …naming the gate the sitting filed"
has "$OUT" "tk-anc, which this ruling sends, brings no return of its own: the stay comes back for tk-new alone" "(STAY-REWORK-KEEP) …and saying the PR brings no return of its own"
# A ruling that reaches two open PRs reworks the one its --pr-anchor names, and
# the gate goes on that PR.
shared_pr; bead tk-child; edge tk-child discovered-from tk-conv
run_signoff --conversation tk-conv --outcome "staying — the retry is reworked" --ruled yes --ruling "fix the retry" --rework --pr-anchor tk-anc --no-wait --stay "the retry backs off"
eq "$RC" 0 "(STAY-REWORK-PICK) a rework stay on a ruling that reaches two open PRs, naming the one it reworks, exits 0"
has "$(calls)" "gctk gate create --type gctk:needs-review --await-id tk-anc --blocks tk-conv" "(STAY-REWORK-PICK) …filing its gate on that PR"
# A rework stay that stops after its rework is filed, before its headline, is
# run again once that rework has closed, with the PR still open. The record
# names the rework, so the re-run files no second one, and the gate goes on the
# PR, whose own status brings the sitting back.
open_pr; setm tk-anc pr_number 41
TAKEAWAY_FAIL=1 run_signoff --conversation tk-conv --outcome "staying — the retry is reworked" --ruled yes --ruling "fix the retry" --rework --no-wait --stay "the retry backs off"
eq "$RC" 1 "(STAY-REWORK-RESTART) a rework stay that stops after its rework is filed exits 1"
eq "$(consequence "ruled: fix the retry")" '{"act":"rework","anchor":"tk-anc","child":"tk-child"}' "(STAY-REWORK-RESTART) …with the rework recorded under its ruling"
eq "$(filed)" 0 "(STAY-REWORK-RESTART) …before any gate"
setf tk-child status closed
REWORKS=$(grep -c '^converse-rework ' "$CALLS" || true)
run_signoff --conversation tk-conv --outcome "staying — the retry is reworked" --ruled yes --ruling "fix the retry" --rework --no-wait --stay "the retry backs off"
eq "$RC" 0 "(STAY-REWORK-RESTART) the same call, run once that rework has closed, exits 0"
has "$OUT" "tk-child, the rework an earlier attempt of this ruling filed on tk-anc, has closed" "(STAY-REWORK-RESTART) …finding the rework closed"
eq "$(grep -c '^converse-rework ' "$CALLS" || true)" "$REWORKS" "(STAY-REWORK-RESTART) …filing no second rework and superseding no review"
has "$(calls)" "gctk gate create --type gctk:needs-review --await-id tk-anc --blocks tk-conv" "(STAY-REWORK-RESTART) …filing its gate on the open PR"
eq "$(acts tk-conv | tr '|' '\n' | grep -c 'back for rework' || true)" 1 "(STAY-REWORK-RESTART) …and the conversation lists the rework once"
# Run again once the PR has closed as well, the stay needs no gate: it names the
# PR's bead, which the entry reads as back.
open_pr; setm tk-anc pr_number 41
TAKEAWAY_FAIL=1 run_signoff --conversation tk-conv --outcome "staying — the retry is reworked" --ruled yes --ruling "fix the retry" --rework --no-wait --stay "the retry backs off"
setf tk-child status closed; setf tk-anc status closed; setm tk-anc merge_result merged
run_signoff --conversation tk-conv --outcome "staying — the retry is reworked" --ruled yes --ruling "fix the retry" --rework --no-wait --stay "the retry backs off"
eq "$RC/$(filed)" "0/0" "(STAY-REWORK-RESTART-MERGED) the same call, run once the rework closed and the PR merged, exits 0, filing no gate"
eq "$(field tk-conv notes | grep -E '^(holding|staying):' | tail -n 1)" "staying: the retry backs off (waits on tk-anc)" "(STAY-REWORK-RESTART-MERGED) …naming the PR's bead, which has closed"
has "$OUT" "tk-anc, the work this stay comes back for, has closed already, so it needs no gate" "(STAY-REWORK-RESTART-MERGED) …saying it needs no gate"
has "$OUT" "it comes back for tk-anc, which has closed" "(STAY-REWORK-RESTART-MERGED) …and that the entry reads it as back"
eq "$(field tk-conv status)" "open" "(STAY-REWORK-RESTART-MERGED) …with the conversation open, ready at once for its return"
# A restart while the rework is still open adopts it, and records nothing anew.
open_pr
TAKEAWAY_FAIL=1 run_signoff --conversation tk-conv --outcome "staying — the retry is reworked" --ruled yes --ruling "fix the retry" --rework --no-wait --stay "the retry backs off"
: > "$CALLS"
run_signoff --conversation tk-conv --outcome "staying — the retry is reworked" --ruled yes --ruling "fix the retry" --rework --no-wait --stay "the retry backs off"
eq "$RC" 0 "(STAY-REWORK-RESTART-OPEN) the same call, run while its rework is open, exits 0"
has "$(calls)" "converse-rework --anchor tk-anc --ruling-bead tk-conv" "(STAY-REWORK-RESTART-OPEN) …sending the rework again, which the writer adopts"
hasnt "$(calls)" "gc.ruling_consequence=" "(STAY-REWORK-RESTART-OPEN) …with the record already naming it"
# After a return the operator sends the PR back again: the earlier stay's gate
# has closed, so the second stay files a gate of its own after its ask, and
# names it.
open_pr
run_signoff --conversation tk-conv --outcome "staying — the retry is reworked" --ruled yes --ruling "fix the retry" --rework --no-wait --stay "the retry backs off"
setf tk-child status closed; setf tk-gate1 status closed; setf tk-conv status in_progress
bset tk-conv "notes=$(field tk-conv notes)"$'\n'"holding: rule on the reworked retry"
REWORK_CHILD=tk-child2 run_signoff --conversation tk-conv --outcome "staying — the timeout is reworked" --ruled yes --ruling "fix the timeout too" --rework --no-wait --stay "the timeout is bounded"
eq "$RC" 0 "(STAY-AGAIN) a second stay after a return, sending the PR back again, exits 0"
has "$(calls)" "converse-rework --anchor tk-anc --ruling-bead tk-conv --ruling fix the timeout too" "(STAY-AGAIN) …sending the second rework"
eq "$(filed)" 2 "(STAY-AGAIN) …filing a gate of its own, since the earlier one has closed"
eq "$(field tk-conv notes | grep -E '^(holding|staying):' | tail -n 1)" "staying: the timeout is bounded (waits on tk-gate2)" "(STAY-AGAIN) …and naming it"
# A PR in another rig's store, or a call under another alias than the
# conversation's holder, cannot carry the gate, so the stay is refused before
# its send.
rig_pr
run_signoff --conversation tk-conv --outcome x "${RULED[@]}" --rework --stay "x"
eq "$RC/$(writes)" "2/0" "(STAY-REWORK-ELSEWHERE) a rework stay on a PR in another rig's store exits 2, writing nothing"
has "$OUT" "is in another store than conversation tk-conv" "(STAY-REWORK-ELSEWHERE) …saying why"
has "$OUT" "ends at the hand-off" "(STAY-REWORK-ELSEWHERE) …and naming the hand-off ending"
open_pr
GC_ALIAS=gc-toolkit/gc-toolkit.mechanik run_signoff --conversation tk-conv --outcome x --ruled yes --ruling "fix the retry" --rework --no-wait --stay "x"
eq "$RC/$(writes)" "2/0" "(STAY-ALIAS) a stay that would file its gate under another alias than the holder's exits 2, writing nothing"
has "$OUT" "this call runs under gc-toolkit/gc-toolkit.mechanik" "(STAY-ALIAS) …naming the alias it runs under"
# A stay that keeps the gate its sitting filed files none, and is refused
# under another alias all the same, before it answers a gate or leaves the
# conversation open under its holder.
closer_case; promised tk-promise tk-work
GC_ALIAS=gc-toolkit/gc-toolkit.mechanik run_signoff --conversation tk-conv --outcome "staying — waits on tk-work" "${STAYING[@]}"
eq "$RC/$(writes)" "2/0" "(STAY-ALIAS-KEPT) a stay on a gate its sitting filed, run under another alias than the holder's, exits 2, writing nothing"
has "$OUT" "this call runs under gc-toolkit/gc-toolkit.mechanik" "(STAY-ALIAS-KEPT) …naming the alias it runs under"
eq "$(field tk-g status)/$(field tk-conv status)" "open/in_progress" "(STAY-ALIAS-KEPT) …so the gate stays owed and the conversation stays claimed by its sitting"

# A ruling that takes the subject's recommendation dispatches the subject, and
# the stay files its gate on the subject once Accept has dispatched it.
recommend
run_signoff --conversation tk-conv --outcome "took the reaction's mol-fix" "${TAKE[@]}" --stay "the fix keeps the dialog's values"
eq "$RC" 0 "(STAY-ACCEPT) a stay that takes the subject's recommendation exits 0"
eq "$(meta tk-anc gc.recommendation)" "" "(STAY-ACCEPT) …taking the recommendation"
has "$(calls)" "gctk gate create --type gctk:needs-review --await-id tk-anc --blocks tk-conv" "(STAY-ACCEPT) …filing its gate on the subject"
case "$(calls)" in
  *"gctk bead accept tk-rec"*"gctk gate create --type gctk:needs-review --await-id tk-anc"*"(waits on tk-gate1)"*) ok "(STAY-ACCEPT) …after Accept's dispatch, then naming that gate" ;;
  *) bad "(STAY-ACCEPT) the gate came before the dispatch, or no line named it: $(calls)" ;;
esac
eq "$(field tk-conv status)" "open" "(STAY-ACCEPT) …with the conversation open"
# A sitting that slings the subject itself files its gate on it first, and the
# stay keeps that gate.
closer_case; promised tk-promise tk-sub
run_signoff --conversation tk-conv --outcome "staying — the report is fixed in place" --ruled yes --ruling "fix it on the report itself" --no-wait --stay "the dialog keeps what is typed"
eq "$RC/$(filed)" "0/0" "(STAY-ON-SUBJECT) a stay on the subject, whose gate the sitting filed, exits 0, filing no gate"
has "$(field tk-conv notes)" "(waits on tk-promise)" "(STAY-ON-SUBJECT) …naming that gate"
# The subject waits on nothing of its own, so a --waiting-on that names it is
# still refused before any write, and the refusal names the gate that brings
# the sitting back for it.
closer_case
run_signoff --conversation tk-conv --outcome x --ruled yes --ruling "fix it on the report itself" --waiting-on tk-sub --stay "the dialog keeps what is typed"
eq "$RC/$(writes)" "2/0" "(STAY-SUBJECT) a stay whose --waiting-on names the subject itself exits 2, writing nothing"
has "$OUT" "the stay comes back for the subject through its gate" "(STAY-SUBJECT) …saying the gate brings the sitting back for it"
has "$OUT" "gctk gate create --type gctk:needs-review --await-id tk-sub --blocks tk-conv" "(STAY-SUBJECT) …naming the command that files it"
closer_case; setm tk-sub gc.recommendation '{"sentence":"build the fix","formula":"mol-fix","gate":"tk-g"}'
run_signoff --conversation tk-conv --outcome x --ruled yes --ruling "take the recommended fix" --waiting-on tk-sub --accept --stay "the dialog keeps what is typed"
eq "$RC" 2 "(STAY-SUBJECT-ACCEPT) a stay that takes the subject's recommendation, waiting on the subject, exits 2"
has "$(meta tk-sub gc.recommendation)" "tk-g" "(STAY-SUBJECT-ACCEPT) …taking nothing"
eq "$(writes)" 0 "(STAY-SUBJECT-ACCEPT) …and writes nothing"
closer_case
run_signoff --conversation tk-conv --outcome x --ruled yes --ruling "fix it on the report once tk-work lands" --waiting-on tk-sub --waiting-on tk-work --close-brief "$BRIEF" --stay "the dialog keeps what is typed"
eq "$RC/$(writes)" "2/0" "(STAY-SUBJECT-BESIDE) a stay on the subject beside other work exits 2, writing nothing"
closer_case
run_signoff --conversation tk-conv --outcome x --ruled yes --ruling "fix it on the report itself" --waiting-on tk-sub
eq "$RC" 2 "(SELF-WAIT) a sign-off that does not stay, waiting on its own subject, exits 2"
has "$OUT" "names the subject itself" "(SELF-WAIT) …saying why"
eq "$(writes)" 0 "(SELF-WAIT) …and writes nothing"
# The subject can close before the return, which still writes what landed as
# its headline and closes the conversation.
closer_case; promised tk-promise tk-work
run_signoff --conversation tk-conv --outcome "staying — waits on tk-work" "${STAYING[@]}"
setf tk-promise status closed; setf tk-work status closed; setf tk-sub status closed; setf tk-conv status in_progress
run_signoff --conversation tk-conv --outcome "landed as agreed" --ruled yes --ruling "build the fix" --no-wait
eq "$RC" 0 "(STAY-RETURN-CLOSED) the return on a subject that has closed exits 0"
eq "$(headline tk-sub)" "landed as agreed" "(STAY-RETURN-CLOSED) …writing what landed as the headline"
eq "$(field tk-conv status)" "closed" "(STAY-RETURN-CLOSED) …and closing the conversation"

# The conversation holds the merge of the PR it discusses, and a stay on that
# PR is taken: on the gate the sitting filed for it, or on the one a rework of
# it files. The subject's --waiting-on may name that PR.
held_pr() {
    fresh; bead tk-anc; setm tk-anc merge_result pull_request_pending
    bead tk-rw; setm tk-rw anchor_bead tk-anc
    conv tk-conv tk-rw; edge tk-anc blocks tk-conv
}
held_pr; promised tk-promise tk-anc
run_signoff --conversation tk-conv --outcome "staying — the PR lands once the rework is in" --ruled yes --ruling "land it once the rework is in" --no-rework --waiting-on tk-anc --close-brief "$BRIEF" --stay "the retry backs off"
eq "$RC" 0 "(STAY-HELD-PR) a stay on the PR whose merge the conversation holds, on the gate the sitting filed for it, exits 0"
has "$(field tk-conv notes)" "(waits on tk-promise)" "(STAY-HELD-PR) …naming that gate"
has "$(calls)" "bd dep add tk-rw tk-anc --type blocks" "(STAY-HELD-PR) …the subject waiting on the PR, as its --waiting-on says"
hasnt "$(calls)" "bd dep add tk-conv" "(STAY-HELD-PR) …and the conversation on nothing but its gate"
held_pr
run_signoff --conversation tk-conv --outcome "staying — the PR is reworked" --ruled yes --ruling "fix the retry" --rework --no-wait --stay "the retry backs off"
eq "$RC" 0 "(STAY-HELD-PR-REWORK) a stay that sends the held PR back exits 0"
has "$(calls)" "gctk gate create --type gctk:needs-review --await-id tk-anc --blocks tk-conv" "(STAY-HELD-PR-REWORK) …filing its gate on that PR"

# A stay that stops partway leaves its first line newest, which the sitting's
# entry reads as a stay whose sign-off has not finished, and the same call run
# again finishes it: here a gate it answers does not close.
closer_case; promised tk-promise tk-work
STUB_GATE_RESOLVE_NOOP=tk-g run_signoff --conversation tk-conv --outcome "staying — waits on tk-work" "${STAYING[@]}"
eq "$RC" 1 "(STAY-STOPS-SHORT) a stay that stops at a gate exits 1"
eq "$(field tk-conv notes | grep -E '^(holding|staying):' | tail -n 1)" "staying: the dialog keeps what is typed" "(STAY-STOPS-SHORT) …its first line already newest, though it stopped after the closer's arm"
eq "$(meta tk-sub gc.dispatch_when_ready_args)" "$CLOSER_ARGS" "(STAY-STOPS-SHORT) …which the line came before"
hasnt "$(field tk-conv notes)" "(waits on" "(STAY-STOPS-SHORT) …naming nothing to wait on"
eq "$(field tk-conv status)" "in_progress" "(STAY-STOPS-SHORT) …and the conversation still claimed"
run_signoff --conversation tk-conv --outcome "staying — waits on tk-work" "${STAYING[@]}"
eq "$RC" 0 "(STAY-STOPS-SHORT) the re-run stays"
eq "$(field tk-conv notes | grep '^staying:' | tr '\n' '|')" "staying: the dialog keeps what is typed|staying: the dialog keeps what is typed (waits on tk-promise)|" "(STAY-STOPS-SHORT) …keeping the first line, which the unfinished call wrote, and naming the gate once"
# The gate the stay files does not land.
open_pr
GATE_FAIL=1 run_signoff --conversation tk-conv --outcome "staying — the retry is reworked" --ruled yes --ruling "fix the retry" --rework --no-wait --stay "the retry backs off"
eq "$RC" 1 "(STAY-GATE-FAILS) a stay whose gate does not land exits 1"
has "$OUT" "the stay's gate on tk-anc was not filed (gctk gate create exited 4)" "(STAY-GATE-FAILS) …saying the gate was not filed"
eq "$(field tk-conv notes | grep -E '^(holding|staying):' | tail -n 1)" "staying: the retry backs off" "(STAY-GATE-FAILS) …its first line newest"
eq "$(field tk-conv status)" "in_progress" "(STAY-GATE-FAILS) …and the conversation still claimed"
run_signoff --conversation tk-conv --outcome "staying — the retry is reworked" --ruled yes --ruling "fix the retry" --rework --no-wait --stay "the retry backs off"
eq "$RC/$(field tk-conv status)" "0/open" "(STAY-GATE-FAILS) the re-run files the gate and stays"
has "$(field tk-conv notes)" "(waits on tk-gate1)" "(STAY-GATE-FAILS) …naming the gate"
# The line that names the gate does not land, after the gate has: the re-run
# finds that gate open on the conversation and keeps it.
open_pr
STUB_UPDATE_FAIL_ON="(waits on" run_signoff --conversation tk-conv --outcome "staying — the retry is reworked" --ruled yes --ruling "fix the retry" --rework --no-wait --stay "the retry backs off"
eq "$RC" 1 "(STAY-LINE-REFUSED) a stay whose line naming the gate the store refuses exits 1"
has "$OUT" "the store refused the staying: line that names what conversation tk-conv waits on" "(STAY-LINE-REFUSED) …saying so"
eq "$(field tk-conv status)/$(filed)" "in_progress/1" "(STAY-LINE-REFUSED) …the conversation still claimed, its gate filed"
run_signoff --conversation tk-conv --outcome "staying — the retry is reworked" --ruled yes --ruling "fix the retry" --rework --no-wait --stay "the retry backs off"
eq "$RC/$(filed)" "0/1" "(STAY-LINE-REFUSED) the re-run stays, filing no second gate"
has "$OUT" "it waits on the gate tk-gate1, which the landing order resolves once tk-anc's PR reads needs-review" "(STAY-LINE-REFUSED) …coming back for the PR it sent back"
hasnt "$OUT" "brings no return of its own" "(STAY-LINE-REFUSED) …and not saying that PR brings no return of its own"
eq "$(field tk-conv notes | grep -E '^(holding|staying):' | tail -n 1)" "staying: the retry backs off (waits on tk-gate1)" "(STAY-LINE-REFUSED) …naming the gate it found open"
eq "$(field tk-conv status)" "open" "(STAY-LINE-REFUSED) …and leaving the conversation open"
# The status write does not land, after the line that names the gate has.
closer_case; promised tk-promise tk-work
STUB_UPDATE_FAIL_ON="--status open" run_signoff --conversation tk-conv --outcome "staying — waits on tk-work" "${STAYING[@]}"
eq "$RC" 1 "(STAY-STATUS-REFUSED) a stay whose status write the store refuses exits 1"
has "$OUT" "its staying: line and what it names are written, and a re-run makes the write" "(STAY-STATUS-REFUSED) …saying what is written"
eq "$(field tk-conv notes | grep -E '^(holding|staying):' | tail -n 1)/$(field tk-conv status)" "staying: the dialog keeps what is typed (waits on tk-promise)/in_progress" "(STAY-STATUS-REFUSED) …its line naming the gate, the conversation still claimed"
run_signoff --conversation tk-conv --outcome "staying — waits on tk-work" "${STAYING[@]}"
eq "$RC/$(field tk-conv status)" "0/open" "(STAY-STATUS-REFUSED) the re-run leaves it open"
closer_case; promised tk-promise tk-work
STUB_UPDATE_FAIL_ON="--append-notes staying:" run_signoff --conversation tk-conv --outcome "staying — waits on tk-work" "${STAYING[@]}"
eq "$RC" 1 "(STAY-FIRST-REFUSED) a stay whose first line the store refuses exits 1"
has "$OUT" "before its other writes; nothing was written" "(STAY-FIRST-REFUSED) …saying nothing was written"
eq "$(writes)" 1 "(STAY-FIRST-REFUSED) …making no write after that one"
eq "$(field tk-g status)" "open" "(STAY-FIRST-REFUSED) …so the gate stays open"
# A stay can run on a conversation that already reads open under its sitting,
# as a ruling made on a visit does, and the operator can dismiss it while the
# call runs. A dismiss closes the conversation and keeps its holder, and here it
# lands just before the stay's first write to it.
closer_case; setf tk-conv status open; promised tk-promise tk-work
STUB_HOOK_AT="bd update tk-conv" STUB_HOOK="$TMP/before-update" DISMISS_BEFORE_UPDATE=1 \
    run_signoff --conversation tk-conv --outcome "staying — waits on tk-work" "${STAYING[@]}"
eq "$RC" 1 "(STAY-DISMISS) a stay on an open conversation that a dismiss closes while it runs exits 1"
has "$OUT" "was closed while this call ran, by a dismiss or another sign-off, so nothing stays" "(STAY-DISMISS) …saying the dismiss closed it"
hasnt "$OUT" "STAYING conversation" "(STAY-DISMISS) …reporting no stay"
has "$(calls)" "bd update tk-conv --if-assignee gc-toolkit/gc-toolkit.tk-conv --if-status open --status open" "(STAY-DISMISS) …through the write guarded on the holder and the open status it read"
eq "$(field tk-conv status)" "closed" "(STAY-DISMISS) …and the conversation stays closed"

# Refusals before any write that a stay makes in every store.
closer_case
run_signoff --conversation tk-conv --outcome x --ruled yes --ruling "build the fix" --waiting-on tk-work --close-brief "$BRIEF" --stay "keep it (waits on tk-work)"
eq "$RC" 2 "(STAY-LIKE-WORK) a --stay ending as the line that names what it waits on does exits 2"
has "$OUT" "the sitting's entry would read it as that line" "(STAY-LIKE-WORK) …saying why"
eq "$(writes)" 0 "(STAY-LIKE-WORK) …and writes nothing"
run_signoff --conversation tk-conv --answer tk-g --ruling "build the fix" --outcome x --waiting-on tk-work --close-brief "$BRIEF" --stay "x"
eq "$RC" 2 "(STAY-ANSWER) --stay beside --answer exits 2"
has "$OUT" "so it takes --ruled yes and no --answer" "(STAY-ANSWER) …saying a stay takes no --answer"
eq "$(writes)" 0 "(STAY-ANSWER) …and writes nothing"
run_signoff --conversation tk-conv --outcome x --waiting-on tk-work --stay "x"
eq "$RC" 2 "(STAY-UNRULED) --stay without --ruled yes exits 2"
has "$OUT" "so it takes --ruled yes and no --answer" "(STAY-UNRULED) …saying a stay takes --ruled yes"
eq "$(writes)" 0 "(STAY-UNRULED) …and writes nothing"
run_signoff --conversation tk-conv --outcome x --ruled yes --ruling "build the fix" --waiting-on tk-work --close-brief "$BRIEF" --stay "the dialog
keeps what is typed"
eq "$RC" 2 "(STAY-LINES) a --stay of more than one line exits 2"
has "$OUT" "--stay takes one line" "(STAY-LINES) …saying it takes one"
eq "$(writes)" 0 "(STAY-LINES) …and writes nothing"
closer_case; setf tk-conv assignee human; setf tk-conv status open; promised tk-promise tk-work
run_signoff --conversation tk-conv --outcome x --ruled yes --ruling "build the fix" --waiting-on tk-work --close-brief "$BRIEF" --stay "x"
eq "$RC" 2 "(STAY-QUEUED) a conversation in the operator's queue has no sitting to stay"
has "$OUT" "open for the sitting that holds it, and it reads open under human" "(STAY-QUEUED) …saying it has no sitting to stay"
eq "$(writes)" 0 "(STAY-QUEUED) …and nothing is written"
# What tells a rig's store from the city's own, and what the conversation waits
# on, are read before any write.
closer_case; promised tk-promise tk-work
STUB_RIGS="" run_signoff --conversation tk-conv --outcome x "${STAYING[@]}"
eq "$RC/$(writes)" "1/0" "(STAY-MAP-UNREAD) a stay whose conversation's store the rig map does not name stops, writing nothing"
has "$OUT" "which decides what its stay waits on, could not be told" "(STAY-MAP-UNREAD) …saying so"
closer_case; promised tk-promise tk-work
STUB_DEP_GARBAGE="tk-conv --type blocks" run_signoff --conversation tk-conv --outcome x "${STAYING[@]}"
eq "$RC/$(writes)" "1/0" "(STAY-WAITS-UNREAD) a stay whose conversation's waits do not list stops, writing nothing"
has "$OUT" "the beads conversation tk-conv waits on could not be read" "(STAY-WAITS-UNREAD) …saying so"

# A member of the subject is no wait of the subject's, and in a rig's store the
# conversation waits on its gate alone, so a stay's --waiting-on on the epic's
# own member reaches the headline as an ending sign-off's does, whose edge bd
# refuses. The stay names the member through the gate the sitting filed for
# it, and the headline waits on nothing.
member_case() {
    fresh; bead tk-epic epic; gate tk-g decomposition; edge tk-epic blocks tk-g
    conv tk-conv tk-epic; edge tk-conv replies-to tk-g
    bead tk-mem; edge tk-mem parent-child tk-epic
}
MEMBER_STAY=(--conversation tk-conv --outcome "staying — waits on the first unit" --ruled yes --ruling "file the parser as the first unit" --stay "the first unit lands the parser")
member_case; promised tk-promise tk-mem
run_signoff "${MEMBER_STAY[@]}" --waiting-on tk-mem
eq "$RC" 1 "(STAY-MEMBER-WAIT) a stay whose --waiting-on is the epic's own member stops, as an ending sign-off does"
has "$(calls)" "bd dep add tk-epic tk-mem --type blocks" "(STAY-MEMBER-WAIT) …at the headline's edge, which bd refuses"
eq "$(field tk-g status)/$(field tk-conv status)" "open/in_progress" "(STAY-MEMBER-WAIT) …before any gate is answered or the conversation stays"
member_case; promised tk-promise tk-mem
run_signoff "${MEMBER_STAY[@]}" --no-wait
eq "$RC" 0 "(STAY-MEMBER) a stay on the gate the sitting filed for the epic's member, with --no-wait, exits 0"
has "$(calls)" "gctk bead takeaway tk-epic staying — waits on the first unit --by converse --no-wait" "(STAY-MEMBER) …its headline waiting on nothing, as an epic's sign-off on its decomposition does"
has "$(field tk-conv notes)" "staying: the first unit lands the parser (waits on tk-promise)" "(STAY-MEMBER) …naming the gate"
eq "$(meta tk-epic gc.dispatch_when_ready)" "" "(STAY-MEMBER) …arming no closer, since the epic's members carry its close"

echo "# in the city's own store a stay waits on its work through an edge, and files no gate"
# The landing order reads no store but a rig's, so nothing there would resolve
# a gate. The city's own store carries the prefix hq, and its subject here is
# assigned, so its assignee sends it on once its wait clears and no validating
# closer is armed, which no pool there would run. Its sitting runs the sign-off
# under the alias its conversation is assigned to.
export GC_ALIAS=gc-toolkit/gc-toolkit.hq-conv
city_case() {
    fresh; bead hq-sub task open gc-toolkit.mechanik; gate hq-g first-reaction; edge hq-sub blocks hq-g
    conv hq-conv hq-sub; edge hq-conv replies-to hq-g
    bead hq-work
}
CITY_STAYING=(--ruled yes --ruling "build the fix" --waiting-on hq-work --stay "the dialog keeps what is typed")
city_case
GC_ALIAS=gc-toolkit/gc-toolkit.mechanik run_signoff --conversation hq-conv --outcome "staying — waits on hq-work" "${CITY_STAYING[@]}"
eq "$RC/$(writes)" "2/0" "(CITY-STAY-ALIAS) a stay in the city's own store, run under another alias than the holder's, exits 2, writing nothing"
eq "$(field hq-g status)/$(field hq-conv status)" "open/in_progress" "(CITY-STAY-ALIAS) …so the gate stays owed and the conversation stays claimed by its sitting"
city_case
run_signoff --conversation hq-conv --outcome "staying — waits on hq-work" "${CITY_STAYING[@]}"
eq "$RC" 0 "(CITY-STAY) a stay in the city's own store exits 0"
eq "$(field hq-g status)" "closed" "(CITY-STAY) …answering the gate, as a sign-off does"
eq "$(field hq-conv status)/$(field hq-conv assignee)" "open/gc-toolkit/gc-toolkit.hq-conv" "(CITY-STAY) …leaving the conversation open under its sitting"
has "$(calls)" "bd dep add hq-conv hq-work --type blocks" "(CITY-STAY) …waiting on the work through a blocks edge"
has "$(field hq-conv notes)" "staying: the dialog keeps what is typed (waits on hq-work)" "(CITY-STAY) …with the staying: line that names the work"
eq "$(filed)" 0 "(CITY-STAY) …and filing no gate"
hasnt "$(calls)" "bd close hq-conv" "(CITY-STAY) …closing nothing"
has "$(acts hq-conv)" "Kept this conversation open until the work it sent lands" "(CITY-STAY) the stay is one of the visit's actions"
has "$OUT" "STAYING conversation hq-conv on hq-sub" "(CITY-STAY) …and it says so"
has "$OUT" "Run the entry now" "(CITY-STAY) …sending the sitting to its entry"
eq "$(nth_write 1)" "bd update hq-conv --append-notes staying: the dialog keeps what is typed" "(CITY-STAY-ORDER) the stay records itself before any other write, naming no work yet"
case "$(calls)" in
  *"--append-notes staying: the dialog keeps what is typed"*"gate resolve hq-g"*"--append-notes staying: the dialog keeps what is typed (waits on hq-work)"*"bd dep add hq-conv hq-work"*"--status open"*) ok "(CITY-STAY-ORDER) …then the gate, then the line that names the work, then the edge, then the status" ;;
  *) bad "(CITY-STAY-ORDER) the writes ran out of order: $(calls)" ;;
esac
run_signoff --conversation hq-conv --outcome "staying — waits on hq-work" "${CITY_STAYING[@]}"
eq "$RC" 0 "(CITY-STAY-RERUN) a re-run of the stay exits 0"
eq "$(field hq-conv notes | grep '^staying:' | tr '\n' '|')" "staying: the dialog keeps what is typed|staying: the dialog keeps what is typed (waits on hq-work)|staying: the dialog keeps what is typed|staying: the dialog keeps what is typed (waits on hq-work)|" "(CITY-STAY-RERUN) …recording the stay again and naming its work again"
setf hq-work status closed; setf hq-conv status in_progress
run_signoff --conversation hq-conv --outcome "landed as agreed" --ruled yes --ruling "build the fix" --no-wait
eq "$RC/$(field hq-conv status)" "0/closed" "(CITY-STAY-RETURN) the return's sign-off closes the conversation"
# Work that closed before the stay's edge is still waited on, and the sitting is
# sent to its entry, which reads it as returned.
city_case; setf hq-work status closed
run_signoff --conversation hq-conv --outcome "staying — waits on hq-work" "${CITY_STAYING[@]}"
eq "$RC" 0 "(CITY-STAY-WORK-CLOSED) a stay whose work has closed already exits 0"
has "$(calls)" "bd dep add hq-conv hq-work --type blocks" "(CITY-STAY-WORK-CLOSED) …waiting on that work"
has "$OUT" "Run the entry now" "(CITY-STAY-WORK-CLOSED) …and sending the sitting to its entry"
# A second stay with more work records itself again, then names all its work.
city_case
run_signoff --conversation hq-conv --outcome "staying — waits on hq-work" "${CITY_STAYING[@]}"
bead hq-work2
run_signoff --conversation hq-conv --outcome "staying — waits on hq-work and hq-work2" --ruled yes --ruling "build the fix" --waiting-on hq-work --waiting-on hq-work2 --stay "the dialog keeps what is typed"
eq "$RC" 0 "(CITY-STAY-MORE) a second stay with more work exits 0"
eq "$(field hq-conv notes | grep '^staying:' | tr '\n' '|')" "staying: the dialog keeps what is typed|staying: the dialog keeps what is typed (waits on hq-work)|staying: the dialog keeps what is typed|staying: the dialog keeps what is typed (waits on hq-work, hq-work2)|" "(CITY-STAY-MORE) …recording itself again, then naming all its work"
has "$(calls)" "bd dep add hq-conv hq-work2 --type blocks" "(CITY-STAY-MORE) …and waiting on the new work"
# A stay that stops at a gate, and one whose edge the store refuses.
city_case
STUB_GATE_RESOLVE_NOOP=hq-g run_signoff --conversation hq-conv --outcome "staying — waits on hq-work" "${CITY_STAYING[@]}"
eq "$RC" 1 "(CITY-STAY-STOPS-SHORT) a stay that stops at a gate exits 1"
eq "$(field hq-conv notes | grep -E '^(holding|staying):' | tail -n 1)" "staying: the dialog keeps what is typed" "(CITY-STAY-STOPS-SHORT) …its first line newest"
run_signoff --conversation hq-conv --outcome "staying — waits on hq-work" "${CITY_STAYING[@]}"
eq "$RC" 0 "(CITY-STAY-STOPS-SHORT) the re-run stays"
eq "$(field hq-conv notes | grep '^staying:' | tr '\n' '|')" "staying: the dialog keeps what is typed|staying: the dialog keeps what is typed (waits on hq-work)|" "(CITY-STAY-STOPS-SHORT) …keeping the first line and naming the work once"
city_case
STUB_DEP_ADD_FAIL=hq-conv run_signoff --conversation hq-conv --outcome "staying — waits on hq-work" "${CITY_STAYING[@]}"
eq "$RC" 1 "(CITY-STAY-EDGE-REFUSED) a stay whose edge the store refuses exits 1"
has "$OUT" "its staying: line names the work" "(CITY-STAY-EDGE-REFUSED) …saying the line naming the work is written"
eq "$(field hq-conv status)" "in_progress" "(CITY-STAY-EDGE-REFUSED) …and the conversation still claimed"
run_signoff --conversation hq-conv --outcome "staying — waits on hq-work" "${CITY_STAYING[@]}"
eq "$RC/$(field hq-conv status)" "0/open" "(CITY-STAY-EDGE-REFUSED) the re-run stays"
city_case; setf hq-conv status open
STUB_HOOK_AT="bd update hq-conv" STUB_HOOK="$TMP/before-update" DISMISS_BEFORE_UPDATE=1 \
    run_signoff --conversation hq-conv --outcome "staying — waits on hq-work" "${CITY_STAYING[@]}"
eq "$RC" 1 "(CITY-STAY-DISMISS) a stay that a dismiss closes while it runs exits 1"
eq "$(field hq-conv status)" "closed" "(CITY-STAY-DISMISS) …and the conversation stays closed"

# A rework there: the stay waits on the rework the call files, read back as
# this conversation's, and on a re-run once that rework has closed it files no
# second one and waits on the closed one.
city_pr() {
    fresh; bead hq-anc; setm hq-anc merge_result pull_request_pending
    gate hq-rev conversation; edge hq-anc blocks hq-rev
    conv hq-conv hq-anc; edge hq-conv replies-to hq-rev
}
CITY_REWORK=(--conversation hq-conv --outcome "staying — the retry is reworked" --ruled yes --ruling "fix the retry" --rework --no-wait --stay "the retry backs off")
city_pr
REWORK_CHILD=hq-child run_signoff "${CITY_REWORK[@]}"
eq "$RC" 0 "(CITY-STAY-REWORK) a rework stay there exits 0"
has "$(calls)" "bd dep add hq-conv hq-child --type blocks" "(CITY-STAY-REWORK) …waiting on the rework the call filed"
has "$(field hq-conv notes)" "(waits on hq-child)" "(CITY-STAY-REWORK) …which its staying: line names"
eq "$(filed)" 0 "(CITY-STAY-REWORK) …and filing no gate"
city_pr
REWORK_CHILD=hq-child REWORK_NO_CHILD=1 run_signoff "${CITY_REWORK[@]}"
eq "$RC" 1 "(CITY-STAY-REWORK-UNREAD) a rework that does not read as this conversation's stops the stay"
has "$OUT" "Sign off without --stay to end at the hand-off" "(CITY-STAY-REWORK-UNREAD) …naming the hand-off ending"
city_pr
REWORK_CHILD=hq-child TAKEAWAY_FAIL=1 run_signoff "${CITY_REWORK[@]}"
setf hq-child status closed
REWORKS=$(grep -c '^converse-rework ' "$CALLS" || true)
REWORK_CHILD=hq-child run_signoff "${CITY_REWORK[@]}"
eq "$RC" 0 "(CITY-STAY-REWORK-RESTART) a rework stay run again once its rework has closed exits 0"
eq "$(grep -c '^converse-rework ' "$CALLS" || true)" "$REWORKS" "(CITY-STAY-REWORK-RESTART) …filing no second rework"
has "$(calls)" "bd dep add hq-conv hq-child --type blocks" "(CITY-STAY-REWORK-RESTART) …and waiting on the closed one"
# A second rework stay with the same text, stopped before it names its work,
# leaves its own first line newest.
city_pr
REWORK_CHILD=hq-child run_signoff "${CITY_REWORK[@]}"
setf hq-child status closed; setf hq-conv status in_progress
REWORK_CHILD=hq-child2 TAKEAWAY_FAIL=1 run_signoff --conversation hq-conv --outcome "staying — the timeout is reworked" --ruled yes --ruling "fix the timeout too" --rework --no-wait --stay "the retry backs off"
eq "$RC" 1 "(CITY-STAY-AGAIN) a second rework stay with the same text, stopped before it names its work, exits 1"
eq "$(field hq-conv notes | grep -E '^(holding|staying):' | tail -n 1)" "staying: the retry backs off" "(CITY-STAY-AGAIN) …leaving its own first line newest"

# The stays the city's own store refuses, each before any write and with no gate.
city_case
run_signoff --conversation hq-conv --outcome x --ruled yes --ruling "build the fix" --no-wait --stay "x"
eq "$RC/$(writes)" "2/0" "(CITY-STAY-NOTHING) a stay with no work to wait on exits 2, writing nothing"
has "$OUT" "so it needs --waiting-on <the work> or --rework" "(CITY-STAY-NOTHING) …saying it needs the work to wait on"
city_case; setm hq-sub gc.recommendation '{"sentence":"build the fix","formula":"mol-fix","gate":"hq-g"}'
run_signoff --conversation hq-conv --outcome x --ruled yes --ruling "take the recommended fix" --no-wait --accept --stay "x"
eq "$RC/$(writes)" "2/0" "(CITY-STAY-ACCEPT) a stay that takes the recommendation with no work to wait on exits 2, writing nothing"
has "$(meta hq-sub gc.recommendation)" "hq-g" "(CITY-STAY-ACCEPT) …taking nothing"
city_case
run_signoff --conversation hq-conv --outcome x --ruled yes --ruling "fix it on the report itself" --waiting-on hq-sub --stay "x"
eq "$RC/$(writes)" "2/0" "(CITY-STAY-SUBJECT) a stay whose work is the subject itself exits 2, writing nothing"
has "$OUT" "because it tracks hq-sub" "(CITY-STAY-SUBJECT) …saying the conversation tracks the subject"
has "$OUT" "the sitting ends at the hand-off" "(CITY-STAY-SUBJECT) …and that the sitting ends at the hand-off"
city_case
run_signoff --conversation hq-conv --outcome x --ruled yes --ruling "build the fix" --waiting-on hq-conv --stay "x"
eq "$RC/$(writes)" "2/0" "(CITY-STAY-SELF) a stay that would wait on its own conversation exits 2, writing nothing"
has "$OUT" "and hq-conv is this conversation" "(CITY-STAY-SELF) …saying so"
city_case; bead tk-work
run_signoff --conversation hq-conv --outcome x --ruled yes --ruling "build the fix" --waiting-on tk-work --stay "x"
eq "$RC/$(writes)" "2/0" "(CITY-STAY-ELSEWHERE) a stay on work in another store exits 2, writing nothing"
has "$OUT" "ends at the hand-off" "(CITY-STAY-ELSEWHERE) …naming the hand-off ending"
city_case; gate hq-g2 waits-for-something
run_signoff --conversation hq-conv --outcome x --ruled yes --ruling "build the fix" --waiting-on hq-g2 --stay "x"
eq "$RC/$(writes)" "2/0" "(CITY-STAY-GATE) a stay whose only wait is a gate exits 2, writing nothing"
has "$OUT" "and each --waiting-on is a gate" "(CITY-STAY-GATE) …saying a gate is no work to wait on"
# Work that waits on the PR whose merge the conversation holds would close a
# cycle bd refuses, so the stay is refused before any write, naming the hold to
# lift, whatever kind of bead the path passes. A path through an edge bd's
# cycle check does not walk refuses nothing.
city_held() {
    fresh; bead hq-anc; setm hq-anc merge_result pull_request_pending
    bead hq-rw task open gc-toolkit.mechanik; setm hq-rw anchor_bead hq-anc
    conv hq-conv hq-rw; edge hq-anc blocks hq-conv
}
CITY_FOLLOW=(--conversation hq-conv --outcome x --ruled yes --ruling "land the follow-up once the PR is in" --no-rework --stay "x")
city_held
run_signoff "${CITY_FOLLOW[@]}" --waiting-on hq-anc
eq "$RC/$(writes)" "2/0" "(CITY-STAY-HOLDS-MERGE) a stay on the PR whose merge the conversation holds exits 2, writing nothing"
has "$OUT" "gc bd dep remove hq-anc hq-conv" "(CITY-STAY-HOLDS-MERGE) …naming the lift of that hold"
bead hq-follow; edge hq-follow blocks hq-anc
run_signoff "${CITY_FOLLOW[@]}" --waiting-on hq-follow
eq "$RC/$(writes)" "2/0" "(CITY-STAY-HOLDS-MERGE-THROUGH) a stay on work that waits on that PR exits 2, writing nothing"
has "$OUT" "hq-follow already waits on hq-conv through hq-anc" "(CITY-STAY-HOLDS-MERGE-THROUGH) …naming the bead that holds the conversation"
bead hq-kid; edge hq-kid parent-child hq-follow
run_signoff "${CITY_FOLLOW[@]}" --waiting-on hq-kid
eq "$RC/$(writes)" "2/0" "(CITY-STAY-HOLDS-MERGE-CHILD) a stay on a child of that work exits 2, writing nothing"
has "$OUT" "hq-kid already waits on hq-conv through hq-anc" "(CITY-STAY-HOLDS-MERGE-CHILD) …through the parent-child edge"
STUB_HOOK_AT="list --id" STUB_HOOK="$TMP/list-id-fails" LIST_DOWN_ID=hq-anc run_signoff "${CITY_FOLLOW[@]}" --waiting-on hq-follow
eq "$RC/$(writes)" "1/0" "(CITY-STAY-HOLDS-MERGE-UNREAD) a stay whose walk does not read stops, writing nothing"
has "$OUT" "could not be read to tell whether one of them waits on conversation hq-conv" "(CITY-STAY-HOLDS-MERGE-UNREAD) …saying so"
bead hq-found; edge hq-found discovered-from hq-anc
run_signoff "${CITY_FOLLOW[@]}" --waiting-on hq-found
eq "$RC" 0 "(CITY-STAY-HOLDS-MERGE-OTHER-EDGE) a stay on work whose path to the PR runs through an edge bd's cycle check does not walk exits 0"
has "$(calls)" "bd dep add hq-conv hq-found --type blocks" "(CITY-STAY-HOLDS-MERGE-OTHER-EDGE) …waiting on that work"
eq "$(filed)" 0 "(CITY-STAY-HOLDS-MERGE-OTHER-EDGE) …and filing no gate"
city_held
gate hq-gpath path-gate; bead hq-tpl; setf hq-tpl is_template true; bead hq-msg message; bead hq-wisp-1; setf hq-wisp-1 ephemeral true
for hid in hq-gpath hq-tpl hq-msg hq-wisp-1; do
  bead hq-via; edge hq-via blocks "$hid"; edge "$hid" blocks hq-anc
  run_signoff "${CITY_FOLLOW[@]}" --waiting-on hq-via
  eq "$RC/$(writes)" "2/0" "(CITY-STAY-WALK-HIDDEN) a stay on work that waits on the held PR through $hid, of a kind bd list hides, exits 2, writing nothing"
  has "$OUT" "hq-via already waits on hq-conv through hq-anc" "(CITY-STAY-WALK-HIDDEN) …naming the bead that holds the conversation through $hid"
done

# The subject's own member is the conversation's wait alone there, which the
# headline leaves out, as before the gate.
city_member_case() {
    fresh; bead hq-epic epic; gate hq-g decomposition; edge hq-epic blocks hq-g
    conv hq-conv hq-epic; edge hq-conv replies-to hq-g
    bead hq-mem; edge hq-mem parent-child hq-epic
}
CITY_MEMBER_STAY=(--conversation hq-conv --outcome "staying — waits on the first unit" --ruled yes --ruling "file the parser as the first unit" --stay "the first unit lands the parser")
city_member_case
run_signoff "${CITY_MEMBER_STAY[@]}" --waiting-on hq-mem
eq "$RC" 0 "(CITY-STAY-MEMBER) a stay on the epic's own member exits 0"
has "$(calls)" "gctk bead takeaway hq-epic staying — waits on the first unit --by converse --no-wait" "(CITY-STAY-MEMBER) …its headline waiting on nothing"
hasnt "$(calls)" "bd dep add hq-epic hq-mem" "(CITY-STAY-MEMBER) …attempting no edge from the epic onto its member"
has "$(calls)" "bd dep add hq-conv hq-mem --type blocks" "(CITY-STAY-MEMBER) …while the conversation waits on the member"
eq "$(filed)" 0 "(CITY-STAY-MEMBER) …and filing no gate"
city_member_case; bead hq-unit; edge hq-unit parent-child hq-mem
run_signoff "${CITY_MEMBER_STAY[@]}" --waiting-on hq-unit
eq "$RC" 0 "(CITY-STAY-MEMBER-DEEP) a stay on a member of the epic's member exits 0"
hasnt "$(calls)" "bd dep add hq-epic hq-unit" "(CITY-STAY-MEMBER-DEEP) …attempting no edge from the epic onto it"
city_member_case; bead hq-dep
run_signoff "${CITY_MEMBER_STAY[@]}" --waiting-on hq-mem --waiting-on hq-dep
eq "$RC" 0 "(CITY-STAY-MEMBER-BESIDE) a stay on the member and on independent work exits 0"
has "$(calls)" "gctk bead takeaway hq-epic staying — waits on the first unit --by converse --waiting-on hq-dep" "(CITY-STAY-MEMBER-BESIDE) …the headline waiting on the independent work alone"
has "$(field hq-conv notes)" "(waits on hq-mem, hq-dep)" "(CITY-STAY-MEMBER-BESIDE) …while the conversation waits on both"
city_member_case
STUB_HOOK_AT="list --id" STUB_HOOK="$TMP/list-id-fails" LIST_DOWN_ID=hq-mem run_signoff "${CITY_MEMBER_STAY[@]}" --waiting-on hq-mem
eq "$RC/$(writes)" "1/0" "(CITY-STAY-MEMBER-UNREAD) a stay whose walk above the member does not read stops, writing nothing"
has "$OUT" "could not be read to tell whether it is a member of hq-epic" "(CITY-STAY-MEMBER-UNREAD) …saying so"

# The ending sign-off is left as it was: its wait on the epic's own member
# reaches the headline, whose edge bd refuses, and it stops there.
export GC_ALIAS=gc-toolkit/gc-toolkit.tk-conv
member_case
run_signoff --conversation tk-conv --outcome "decomposed — the first unit is building" --ruled yes --ruling "file the parser as the first unit" --waiting-on tk-mem
eq "$RC" 1 "(MEMBER-ENDING) an ending sign-off that waits on the epic's own member stops"
has "$(calls)" "bd dep add tk-epic tk-mem --type blocks" "(MEMBER-ENDING) …at the headline's edge, which bd refuses"
eq "$(field tk-g status)/$(field tk-conv status)" "open/in_progress" "(MEMBER-ENDING) …before any gate is answered or the conversation closes"

echo
echo "converse-signoff: $PASS passed, $FAIL failed"
[ "$FAIL" -eq 0 ]
