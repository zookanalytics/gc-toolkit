#!/usr/bin/env bash
# converse-signoff.sh — a sitting's sign-off: the durable trace it owes, written
# in one order every time.
#
# A sitting holds one conversation, a task that tracks the subject and replies
# to each human gate it answers. When the operator ruled (--ruled yes), the
# sign-off:
#   1. carries out what the ruling does to an open PR it reaches, the subject
#      or a bead a gate it answers releases: its rework, through
#      converse-rework.sh (--rework), which goes to the PR's review run as an
#      ask carrying the checks --check names and the waits --rework-waiting-on
#      names, with the conversation as its source and nothing superseded, since
#      the run triages the head its fix pushes; or its retirement, through
#      pr-dispose.sh, which records the disposition and closes the PR
#      (--retire). Either one runs in that PR's own rig, its store, pool and
#      checkout, whichever rig the conversation lives in, and the PR it acts on
#      is recorded on the conversation before it acts, so a re-run of the same
#      ruling acts on the same PR even once that PR has closed. The rework is
#      recorded there too once it is filed, so a re-run once it has closed files
#      no second one;
#   2. writes the subject's headline through gctk bead takeaway, and stops
#      when the takeaway refuses it, then, when the ruling leaves the subject
#      waiting on work, its close brief and the arm of its validating closer,
#      and lifts a hold:mayor that would keep that arm from sending it, and
#      last appends the ruling to the subject's notes through gctk bead note,
#      under `## Ruled (<time>, conversation <id>)`, and stops when the note
#      does not land;
#   3. resolves each open gate the conversation replies to with
#      `ruled: <ruling>`, except each one --leave names, and reads each back. bd
#      resolves a closed gate without changing it and reports success either
#      way, so a close reason other than this one means another answer reached
#      the gate first: a filer's withdrawal, an Accept, another sitting, or a
#      person at the command line. The first answer wins, and the sign-off
#      reports it;
#   4. takes the subject's recommendation when the ruling takes it (--accept),
#      through gctk bead accept, the one writer that starts a recommendation,
#      named with the question the sign-off read, so a recommendation recorded
#      since for another question is refused rather than taken: under the
#      subject's acceptance lock it answers the recommendation's question,
#      which step 3 leaves to it, starts the recommended formula at the
#      subject and clears the recommendation, or finishes an acceptance an
#      earlier Accept left unfinished without starting it again;
#   5. closes the conversation, or, when the operator agreed that the sitting
#      stays (--stay), leaves it open, waiting for the work the stay comes
#      back for;
#   6. draws the comment that shows the visit on the subject's PR again, from
#      the conversation, once it is closed.
# What it does to the subject's universe is recorded on the conversation as it
# lands, one comment in plain words for each act: the rework or the retirement,
# the ruling once the gates carry it, and the recommendation taken. The comment
# on the PR shows the conversation's comments as the visit's actions.
# A gate can hold a merge, and resolving it releases the merge, so everything
# the ruling puts in the merge's way is written before step 3: the rework
# child's blocks edge, the closed PR, and each wait the headline wires. The
# beads each gate releases are read before the first write, so a gate that
# releases an open PR other than the subject, such as an epic member's gate the
# epic's sitting answers, or a gate about the subject and another PR, puts the
# question of that PR to the ruling just as an open-PR subject does.
#
# A ruling is not an approval: the merge counts only an Approve review on GitHub
# from an account other than the city's. So the headline says when an open PR
# the ruling leaves standing still needs one, naming one PR and counting several
# so the clause fits the cap, and a printed line gives the sitting each PR's
# link. Whether one is still needed is read from the PR's status, the one its
# status: label shows (`gctk pr status`). needs-review means a person's review is
# all that is left: an Approve, or a request for changes, which holds the merge
# whatever approval stands until its author approves or it is dismissed. A PR
# the city is still changing or landing, or one a person must clear first, asks
# for no Approve yet. For a PR on the pending record the status also carries the
# evaluator's conditions, which say whether an approval stands and name the
# account behind each standing request for changes. A PR whose approval stands
# needs no Approve, and its line names whose request holds its merge. A request
# beside no approval is named on the line too. The sign-off cannot tell which
# login is the operator's, so each line reads true whichever it is. A status
# with no conditions, as on the old record, does not say whether an approval
# stands, so needs-review there asks for one. The statuses are read before the
# first write, each call bounded at 20 seconds, since a PR on the pending record
# is read from GitHub, so a stalled read cannot hold the ruling's writes. A PR
# whose status does not read counts as needing one: a needless ask costs a
# glance, and a missed one leaves the PR unmerged.
#
# A sitting that stays for the return (--stay) runs steps 1 to 4 as a sign-off
# does, so the record is as complete as a sign-off leaves it: the subject's
# headline, its wait on the work, its close brief and its validating closer's
# arm, and the gates answered. Step 5 then keeps the conversation open for the
# sitting's return. The sitting's entry (converse-entry.sh) reads the stay from
# two `staying:` lines in the conversation's notes, so a restart anywhere in the
# call finds what the call did. The first, `staying: <text>`, comes before every
# other write and names nothing to wait on: a restart that finds it newest finds
# a stay whose sign-off has not finished, not a hold that stands or a sitting
# that held nothing. Once steps 1 to 4 have landed, the second,
# `staying: <text> (waits on <ids>)`, names what the conversation waits on.
# Last, one write guarded on the holder and the status it read leaves it open
# under the sitting that holds it, so it is no longer claimed work, and a
# conversation a dismiss closed while the call ran fails that guard and does not
# stay. Gas City then sleeps the sitting once no tab is attached, under the
# template's sleep_after_idle, and wakes the same session, with its thread, once
# nothing open blocks the conversation: it is then ready work assigned to the
# sitting (gascity cmd/gc/compute_awake_set.go, the assigned-work demand and the
# idle sleep it exempts). An attach in between wakes the sitting and changes
# nothing, and it sleeps again once the tab detaches. A sitting still up then is
# kept up for its ready conversation and gets no turn from it, so Gas City's
# notice that a blocker closed (the core order cascade-nudge-on-blocker-close)
# brings it back. What closed before the conversation waited on it neither
# wakes the sitting nor sends it that notice, so the call ends by sending the
# sitting to its entry, which reads it as returned.
#
# The conversation waits on one gate of the type gctk:needs-review
# (services/gctk/gate), which blocks the conversation and awaits the one piece
# of work the stay comes back for. The landing order resolves it once that
# work's PR reads needs-review or merging in its own right, or once the work
# closes, and puts the conversation's hold on the PR first. An open gate the
# sitting filed for work it sent itself, through `gctk gate create` before it
# signed off, is the stay's, and the call files none beside it. Otherwise the
# piece is what the call itself sends: the PR its --rework sends back, or else
# the subject its --accept dispatches. The call files that piece's gate through
# `gctk gate create` once the send and the waits it writes have landed, since
# the verb's stall check reads the rework's ask and the headline's edges. A
# piece that has closed by then needs no gate, and the second line names the
# piece itself, which the entry reads as returned. Otherwise it names the gate.
# A call that sends neither, on a conversation with no open gate, is refused
# before any write, and so is one whose piece is in another store, which ends at
# the hand-off. --waiting-on stays the subject's wait alone, as in a sign-off
# that ends: the conversation waits on no --waiting-on bead and on no ask.
#
# A ruling given on a turn that does not sign off (--answer) runs steps 1 to 3
# for the gates --answer names, and step 4 when it takes the recommendation,
# and stops there: the conversation stays open under its sitting, and the
# sign-off later reads each of those gates as already cleared.
#
# Cut short (--ruled no), it writes the headline, leaves every gate the
# conversation replies to open and owed, with its reply in place for the next
# sitting, and hands the conversation back to the operator's queue with one
# write guarded on the sitting that holds it and the status it read. A
# conversation that reads closed, before that write or because a dismiss closed
# it first, stays closed. The comment on the PR stays as it is, because an open
# conversation's comment shows nothing the hand-back changes.
#
# It resolves no gate its conversation does not reply to: a gate the sitting
# never took up stays for whoever owes it. The gates are read from the
# conversation's own row (`gc bd list --id <task>`), whose edges keep a reply
# onto a gate in another store. Every read the sign-off depends on runs before
# its first write and fails closed, because a read that fails is no proof that
# nothing stands.
#
# What waits on the subject is the caller's to state: one --waiting-on per bead
# it ROUTED work into, --no-wait when it settled the subject and nothing is
# waiting, and NEITHER where the subject is parked for a person. The scripts it
# runs (bead-store.sh, rig-map.sh, converse-rework.sh, pr-dispose.sh,
# pr-sitting-comment.sh) are its siblings in the pack's assets/scripts, found
# through pack_script.
#
# A ruling that leaves the subject waiting on work, a bead in the subject's own
# store that is no gate, also arms the subject's validating closer
# (mol-validate-close), the waits skill's "Have a bead checked and closed once
# other work lands". Once that work lands, the deferred-dispatch pass slings the
# closer, which checks the close brief (--close-brief) against what landed and
# closes the subject or puts it to a person. The headline's edges hold the
# subject only until the work closes and send it nowhere, so the arm is what
# brings it back. The brief and the arm are written in the subject's own rig,
# whose polecat pool runs the closer, after the headline has written those
# edges, and before any gate is answered. A subject held for placement carries
# Gas City's hold:mayor, and the deferred-dispatch pass sends no arm while that
# label holds its bead, so once the arm stands the sign-off lifts every spelling
# of it there, also before any gate is answered: the ruling places the subject,
# and its closer is its next actor. A closer already armed is the one the
# ruling arms, so it is armed no second time. Once its arm has sent it, a
# ruling made while its run works the subject arms it again, and Gas City
# refuses that second launch while the run is live. No closer is armed for a
# subject that something else sends on once its wait clears: an arm of another
# dispatch, a route or an assignee, or its own merge or members, when it is an
# anchor or an epic. Nor for one in the city's own store, whose closer no pool
# runs: a person closes that one, on a human gate that names the work.
#
# Usage:
#   converse-signoff.sh --conversation <task> --outcome "<headline, ≤140 chars>" \
#     [--subject <id>] [--ruled yes|no] [--ruling "<one line>"] \
#     [--leave <gate> ...] [--answer <gate> ...] \
#     [--no-wait | --waiting-on <bead> ... [--close-brief "<text>"]] \
#     [--rework [--check <check> ...] [--rework-waiting-on <bead> ...] | --no-rework | --retire <kind> [--successor <bead>]] \
#     [--pr-anchor <bead>] [--accept [--var <key>=<value> ...]] [--stay "<text>"]
#   --outcome is the subject's headline, and the close reason the sittings card
#   falls back to. A PR the ruling leaves standing with no Approve review adds a
#   clause saying so, which counts toward the cap. --ruled defaults to `no`.
#   --ruled yes requires --ruling, the answer each gate resolves with.
#   --subject, when given, must be the bead the conversation tracks.
#   --leave (with --ruled yes) names a gate the conversation replies to that the
#   ruling leaves owed: it stays open, and its reply stays as the record that
#   this conversation took it up.
#   --answer names a gate the conversation replies to that the ruling answers
#     on a turn that does not sign off. It carries a ruling, so it takes
#     --ruling and the open-PR answer below; it releases no subject and leaves
#     every other gate as it is, so --ruled no and --leave are refused beside
#     it.
#   --rework | --no-rework | --retire <kind> (with a ruling): what the ruling
#     does to an already-published PR it reaches: the subject when it owns an
#     open PR (merge_result pull_request_pending or pull_request_head_changed
#     on the pending record), the PR whose merge this
#     conversation holds, the anchor that depends on the conversation through a
#     blocks edge, and each bead owning an open PR that a human gate the ruling
#     answers releases, while the gate is open or once this ruling's own answer
#     has closed it, so a re-run reaches the PRs an earlier attempt did. A
#     ruling that reaches one must give one of them;
#     given none, it is refused with nothing written. --rework says the PR's branch must change: the rework is filed
#     against that PR's anchor, sourced by this conversation, and refused while
#     a rework the conversation filed for another ruling is open. --no-rework
#     says the branch of each such PR stands.
#     --retire says the PR will not land: pr-dispose.sh records the disposition
#     under <kind> (re-homed, folded, fixed-upstream, duplicate or not-needed)
#     and closes the PR. Its successor is --successor, the bead that carries
#     the work now, which every kind but not-needed requires; under not-needed
#     it defaults to this conversation, the evidence that ruled the work out.
#     --rework and --retire act on one PR, the one the ruling reaches, else
#     the subject. The rework or the retirement runs in that PR's rig, after
#     one write that records the PR on the conversation (gc.ruling_consequence)
#     and before every other write, and when it does not complete nothing else
#     is written. A re-run of the same ruling with the same answer acts on the
#     PR the record names, the one --pr-anchor named or the ruling reached
#     then, even once it has closed, as a retired PR's anchor closes when the
#     landing order consummates its disposition; a PR
#     that reads closed has nothing left for the rework or the retirement to
#     do, so the re-run goes on without it.
#     The record also names the child a --rework filed, written once
#     converse-rework.sh reports it, and a re-run that finds that child closed
#     files no second rework and supersedes no review again: the ruling's
#     rework is done, and a stay waits on that child. A re-run whose record
#     names the PR and no child, after an attempt that stopped before its
#     child was recorded, adopts an open rework of this conversation on that
#     PR and records it, and is refused before any write while a closed one
#     that no recorded answer names stands, since that attempt may have filed
#     it.
#   --check <check> (with --rework, repeatable) names a check the ruling sends
#     back, from the check index. The rework is an ask the PR's review run
#     takes, which carries the checks, and the run picks each at the first head
#     it judges once it can take the ask.
#   --rework-waiting-on <bead> (with --rework, repeatable) names a bead the
#     ruling's rework waits on, such as the anchor of another PR that must land
#     first. It is the rework's wait, where --waiting-on is the subject's. The
#     ask carries it as its own blocks edge from the create that files it
#     (gctk review ask --waiting-on), so no run takes the ask before that bead
#     closes. The bead must carry the PR's id prefix and be in its store, or
#     the ask is refused with nothing filed. A re-run whose earlier attempt
#     filed the rework stops, with nothing written, while the PR is open,
#     unless that rework waits on each bead it names, since a run can take it,
#     or may have, before that work lands.
#   --pr-anchor <bead> names the PR --rework or --retire acts on when the
#     ruling reaches more than one, which it requires; every other one the
#     ruling reaches stands. A sign-off files one rework, so a second PR whose
#     branch must change takes a ruling of its own: the gate that releases it
#     stays owed until then. A re-run may name the PR an earlier attempt of the
#     same ruling recorded, even once it has closed.
#   --accept (with a ruling) says the ruling takes the subject's
#     recommendation, which an agent that asked the operator recorded on the
#     subject (gctk bead recommend), naming the question it answers, a human
#     gate under any key that holds the subject. That question must be one the
#     ruling answers: the conversation replies to it, and on a turn that does
#     not sign off --answer names it. A recommendation another bead records,
#     such as an epic's member's, is that bead's, which --accept does not take.
#     Step 3 leaves the question to step 4, which runs gctk bead accept, the one
#     writer that starts a recommendation, so the sitting never slings it
#     itself. Under Accept's lock and its token, a start an earlier Accept
#     already poured is finished and not sent again, even when that Accept
#     stopped before it finished, and a recommendation an earlier attempt's
#     Accept took and cleared is read as taken. Refused before any write when
#     Accept would not take the recommendation once the ruling's other answers
#     land, such as while a hold the ruling does not answer holds the subject.
#     A question another answer closed first is not refused: that answer
#     stands, and step 4 reports it.
#   --var <key>=<value> (with --accept, repeatable) is a var the ruling settled
#     for the recommendation's formula, such as mol-design-convoy's
#     design_gated=false, which takes the place of the recommendation's var of
#     that key. Accept passes each one to its sling. A start an earlier Accept
#     already made keeps the vars it was made with.
#   --close-brief "<text>" (with a ruling and --waiting-on) is the claim the
#     subject's validating closer checks once the work the subject waits on
#     lands: what that landing settles on the subject, and what to check once
#     it has. It is required when the closer is armed, refused where it is not,
#     and appended to the subject's notes as its close brief, unless the
#     subject's latest close brief is already this one, held on the same work.
#   --stay "<text>" (with --ruled yes) keeps the conversation open for the
#     sitting's return instead of closing it. <text> is what the sitting
#     compares the work with on its return, what the operator agreed, in one
#     line. The conversation's notes carry it as `staying: <text>` from the
#     call's first write, and as `staying: <text> (waits on <ids>)` once all
#     but the wait has landed, so a <text> that itself ends in
#     "(waits on ...)" is refused. It is refused on a conversation no sitting
#     holds, and from a call under another alias ($GC_ALIAS) than the sitting's
#     that holds it, before any write.
#     The stay waits on one gctk:needs-review gate on the
#     conversation, which the second line names. It keeps an open one the
#     sitting filed. Otherwise it files one, under the sitting's own alias,
#     on the PR --rework sends back, or else on the subject --accept
#     dispatches, once every other write of the call has landed. It is
#     refused before any write when the call sends neither and the
#     conversation has no open gate, naming the command that files one, and
#     saying the work is back when a gate the sitting filed has closed with no
#     stay waiting on it; and when the piece it would file for is in another
#     store. A gate the verb refuses once the send has landed, as for a piece
#     that cannot move until something the conversation holds has landed,
#     stops the call, and the same call finishes the stay once that is
#     settled. Each
#     --waiting-on bead is the subject's wait alone, and may be the PR whose
#     merge the conversation holds.
#     The sitting signs off on its return with the same call less
#     --stay, with --no-wait in place of its --waiting-on and --close-brief,
#     and with --no-rework in place of a --rework, whose child has landed. The
#     return leaves out the --pr-anchor that named the PR the rework went to,
#     since --pr-anchor goes only with --rework or --retire, and --no-rework
#     leaves every PR the ruling reaches standing. It leaves out each --check
#     and --rework-waiting-on too, which go only with --rework. The closer the
#     stay armed already checks that work, and a --waiting-on on work that has
#     landed would arm it again once its arm has sent it.
# Exit: 0 signed off, or with --answer the named gates answered, or with --stay
#   the conversation left waiting for its return; 1 stopped short — a read
#   failed, the rework did not file or its record did not land, the PR did not
#   retire, the headline, the close brief, the closer's arm or the lift of the
#   subject's hold:mayor did not land, a gate did not close, the
#   recommendation was not taken, the stay's gate was not filed, or the
#   conversation did not close, hand back or stay — so do NOT post the
#   sign-off, or report the ruling as carried out;
#   repair what it names and re-run, which repeats every write it made safely;
#   2 refused before any write: usage, a conversation that is not one, a gate
#   it does not reply to, a ruling that reaches an open PR and gave
#   none of --rework, --no-rework and --retire, a --rework or --retire on a
#   ruling that reaches more than one open PR without a --pr-anchor naming one
#   of them, or an --accept whose recommendation's question the ruling does
#   not answer, no recommendation on the subject, or one Accept would not take
#   once the ruling's other answers land, unless another answer closed its
#   question first, or a --var without --accept or not of the
#   form <key>=<value>, or a ruling that leaves the subject waiting on work its
#   closer would check with no --close-brief, a --close-brief where no closer
#   is armed, a subject waiting on work in the city's own store, or a
#   --waiting-on that names the subject itself, or a stay refused as --stay
#   says.
set -u

# >>> control-char-scrub
# A raw C0 byte inside a JSON string aborts jq on the whole payload, so every
# C0 byte (U+0000-U+001F) is scrubbed before jq, LF included. DEL and bytes
# above 0x1F pass through raw, which JSON permits; the output feeds jq, so
# dropping a structural LF or TAB just minifies.
scrub() { tr -d '\000-\037'; }
# <<< control-char-scrub

CONVERSATION=""
SUBJECT=""
OUTCOME=""
RULED=""
RULING=""
PR_ANSWER=""
RETIRE_KIND=""
SUCCESSOR=""
PR_PICK=""
ACCEPT=""
ACCEPT_VARS=()
CHECKS=()
REWORK_WAITS=()
WAIT=()
WAIT_IDS=""
CLOSE_BRIEF=""
STAY=""
LEAVE=()
ANSWER_GATES=()
UNDONE="NOT SIGNED OFF — do NOT post the sign-off."

HERE="$(cd "$(dirname "$0")" && pwd)"
# The one read of a bead's human gates in shell, and the rule of which of them
# still hold it. Exposes bd_human_gates and
# $HUMAN_GATE_JQ, and the die this script reports through.
# shellcheck source=bd-lib.sh
. "$HERE/bd-lib.sh" || { echo "converse-signoff: cannot source bd-lib.sh from $HERE" >&2; exit 2; }
DIE_STATUS=2
# The arm of a subject's validating closer is gctk's, from the binary the city
# builds.
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
# stopped <why> — refuse the sign-off (exit 1). Whatever ran before it is a write
# a re-run repeats safely.
stopped() {
  echo "converse-signoff: $1" >&2
  echo "$UNDONE Repair what is named above, then re-run this call."
  exit 1
}
# pr_answer <rework|no-rework|retire> — the one answer to what a ruling does to
# an open PR.
pr_answer() {
  [ -z "$PR_ANSWER" ] || [ "$PR_ANSWER" = "$1" ] || die "--rework, --no-rework and --retire answer one question; give one"
  PR_ANSWER="$1"
}
# show_row <id> — the bead's row from `gc bd show <id> --json`, one line of
# JSON, or nothing (status 1) when it does not read as that bead.
show_row() {
  gc bd show "$1" --json 2>/dev/null | scrub \
    | jq -ce --arg id "$1" 'if type == "array" then (.[0] | select((.id // "") == $id)) else error("unread") end' 2>/dev/null
}

# accept_answer <close reason> — 0 when the reason is Accept's answer,
# "ruled: accepted: <sentence> accept:<token>".
accept_answer() { printf '%s' "$1" | grep -qE '^ruled: accepted: .* accept:[0-9a-f]{16}$'; }

# pack_script <name> — <name> beside this script, in the copy of the pack that
# is running. Every script this sign-off runs is found through it. Non-zero,
# printing nothing, when the pack does not carry it.
pack_script() {
  [ -x "$HERE/$1" ] || return 1
  printf '%s' "$HERE/$1"
}

# rig_map — read the city's rig map into RIG_MAP through rig-map.sh, once for
# the call. Non-zero, with RIG_MAP_ERR saying why, when it does not read.
# rig_row <prefix> — the map's one row for the store whose prefix is <prefix>,
# one line of JSON, or nothing when no one rig carries it.
RIG_MAP=""
RIG_MAP_ERR=""
rig_map() {
  local rm out
  [ -z "$RIG_MAP" ] || return 0
  rm=$(pack_script rig-map.sh) || { RIG_MAP_ERR="no rig-map.sh beside $0"; return 1; }
  out=$("$rm" 2>&1) || { RIG_MAP_ERR="the rig map did not read ($(printf '%s' "$out" | tr '\n' ' '))"; return 1; }
  RIG_MAP="$out"
}
rig_row() {
  printf '%s' "$RIG_MAP" | scrub | jq -c --arg p "$1" '[ .rigs[]? | objects | select(.prefix == $p) ] | if length == 1 then .[0] else empty end' 2>/dev/null
}

# record_action <text> — record an act this sign-off took on the conversation,
# as a comment in plain words, which the comment that shows the visit on the
# subject's PR lists among its actions. A re-run finds the comment an earlier
# attempt recorded and adds no second one. The act itself is recorded where it
# lands, so a comment that does not land is reported and the sign-off goes on.
record_action() {
  local have
  have=$(gc bd comments "$CONVERSATION" --json 2>/dev/null | grep -av '^gc bd:' | scrub \
    | jq -r --arg t "$1" 'if type == "array" then any(.[]; objects | (.text // "") == $t) else "unread" end' 2>/dev/null)
  [ "$have" = true ] && return 0
  gc bd comment "$CONVERSATION" "$1" >/dev/null 2>&1 \
    || echo "converse-signoff: the action \"$1\" was not recorded on $CONVERSATION, so the visit's comment on the PR will not list it"
}
# pr_label <anchor> — the PR an anchor carries, named as a reader of the
# subject's PR knows it: by its number when it lives in the subject's rig, whose
# repository that number links into, and only as a PR of another repository
# when it does not, so no other rig is named.
pr_label() {
  local n
  if [ "${1%%-*}" != "${SUBJECT%%-*}" ]; then printf 'a PR in another repository'; return 0; fi
  n=$(show_row "$1" | jq -r '(.metadata // {}).pr_number // "" | tostring' 2>/dev/null)
  case "$n" in ''|*[!0-9]*) printf 'the PR of %s' "$1" ;; *) printf 'PR #%s' "$n" ;; esac
}

# The one definition of a conversation's shape. Exposes $CONVERSATION_JQ, and
# $STAY_GATE_TYPE and $STAY_GATE_JQ, the reading of a stay's gate.
# shellcheck source=conversation.sh
. "$HERE/conversation.sh" || die "cannot source conversation.sh from $HERE"
# The one gc.work_outcome stamp a conversation gets before it closes, shared
# with gc-helm.sh dismiss. Exposes work_outcome_noop.
# shellcheck source=work-outcome.sh
. "$HERE/work-outcome.sh" || die "cannot source work-outcome.sh from $HERE"
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
# The one definition of a dispatch path, the route or the arm that sends a bead
# on once nothing holds it. Exposes $DISPATCH_PATH_JQ.
# shellcheck source=dispatch-path.sh
. "$HERE/dispatch-path.sh" || die "cannot source dispatch-path.sh from $HERE"

while [ $# -gt 0 ]; do
  case "$1" in
    --conversation) shift; [ $# -gt 0 ] || die "--conversation needs a value"; CONVERSATION="$1" ;;
    --subject)    shift; [ $# -gt 0 ] || die "--subject needs a value"; SUBJECT="$1" ;;
    --outcome)    shift; [ $# -gt 0 ] || die "--outcome needs a value"; OUTCOME="$1" ;;
    --ruled)      shift; [ $# -gt 0 ] || die "--ruled needs yes|no"; RULED="$1" ;;
    --ruling)     shift; [ $# -gt 0 ] || die "--ruling needs a value"; RULING="$1" ;;
    --leave)      shift; [ $# -gt 0 ] || die "--leave needs a gate id"; LEAVE+=("$1") ;;
    --answer)     shift; [ $# -gt 0 ] || die "--answer needs a gate id"; ANSWER_GATES+=("$1") ;;
    --rework)     pr_answer rework ;;
    --no-rework)  pr_answer no-rework ;;
    --retire)     shift; [ $# -gt 0 ] || die "--retire needs a kind"; pr_answer retire; RETIRE_KIND="$1" ;;
    --successor)  shift; [ $# -gt 0 ] || die "--successor needs a bead id"; SUCCESSOR="$1" ;;
    --pr-anchor)  shift; [ $# -gt 0 ] || die "--pr-anchor needs a bead id"; PR_PICK="$1" ;;
    --check)      shift; [ $# -gt 0 ] || die "--check needs a check's name"; CHECKS+=(--check "$1") ;;
    --rework-waiting-on) shift; REWORK_WAIT="${1:-}"
                  # gctk review ask trims a wait's id, and a re-run compares this
                  # value with the ask's edges, so it is trimmed here too.
                  REWORK_WAIT="${REWORK_WAIT#"${REWORK_WAIT%%[![:space:]]*}"}"; REWORK_WAIT="${REWORK_WAIT%"${REWORK_WAIT##*[![:space:]]}"}"
                  [ -n "$REWORK_WAIT" ] || die "--rework-waiting-on needs a bead id"; REWORK_WAITS+=(--waiting-on "$REWORK_WAIT") ;;
    --accept)     ACCEPT=yes ;;
    --var)        shift; [ $# -gt 0 ] || die "--var needs <key>=<value>"
                  case "$1" in
                    *$'\n'*) die "--var takes <key>=<value> on one line" ;;
                    [!=]*=*) ACCEPT_VARS+=(--var "$1") ;;
                    *)       die "--var takes <key>=<value>, not '$1'" ;;
                  esac ;;
    --no-wait)    WAIT+=(--no-wait) ;;
    --waiting-on) shift; [ $# -gt 0 ] || die "--waiting-on needs a bead id"; WAIT+=(--waiting-on "$1"); WAIT_IDS="${WAIT_IDS:+$WAIT_IDS }$1" ;;
    --close-brief) shift; [ -n "${1:-}" ] || die "--close-brief needs the brief's text"; CLOSE_BRIEF="$1" ;;
    --stay)       shift; [ -n "${1:-}" ] || die "--stay needs what the sitting compares the work with once it lands, in one line"; STAY="$1" ;;
    -h|--help)    sed -n '2,/^set -u$/p' "$0" | sed '$d' | sed 's/^# \{0,1\}//'; exit 0 ;;
    *)            die "unknown argument '$1'" ;;
  esac
  shift
done

[ -n "$CONVERSATION" ] || die "--conversation is required"
[ -n "$OUTCOME" ] || die "--outcome is required"
[ "${#ACCEPT_VARS[@]}" -eq 0 ] || [ -n "$ACCEPT" ] \
  || die "--var requires --accept: it is a var of the recommendation's dispatch"
case "${RULED:-no}" in yes|no) ;; *) die "--ruled must be yes or no" ;; esac
ANSWERING=""
if [ "${#ANSWER_GATES[@]}" -gt 0 ]; then
  ANSWERING=yes
  [ "${RULED:-yes}" = yes ] || die "--answer carries a ruling, so it cannot be --ruled no"
  [ -n "$RULING" ] || die "--answer requires --ruling (the answer each gate it names resolves with)"
  [ "${#LEAVE[@]}" -eq 0 ] || die "--answer resolves only the gates it names, so --leave has nothing to leave"
  RULED=yes
  UNDONE="NOT ANSWERED — do NOT tell the operator the ruling is carried out."
fi
RULED="${RULED:-no}"
if [ "$RULED" = yes ]; then
  [ -n "$RULING" ] || die "--ruled yes requires --ruling (the answer each gate resolves with)"
else
  [ -z "$PR_ANSWER" ] || die "--rework, --no-rework and --retire require a ruling (they answer what it does to an open PR)"
  [ "${#LEAVE[@]}" -eq 0 ] || die "--leave requires --ruled yes: a cut-short sign-off leaves every gate open"
  [ -z "$ACCEPT" ] || die "--accept requires a ruling (--ruled yes, or --answer): it takes the recommendation the operator ruled to take"
fi
if [ -n "$CLOSE_BRIEF" ]; then
  [ "$RULED" = yes ] || die "--close-brief requires a ruling (--ruled yes, or --answer): it is the claim the subject's validating closer checks once the work the ruling sent lands"
  [ -n "$WAIT_IDS" ] || die "--close-brief requires --waiting-on <the work>: it is the claim the subject's validating closer checks once that work lands"
fi
if [ -n "$STAY" ]; then
  [ "$RULED" = yes ] && [ -z "$ANSWERING" ] \
    || die "--stay keeps the conversation open in place of a sign-off's close, so it takes --ruled yes and no --answer"
  case "$STAY" in *$'\n'*) die "--stay takes one line" ;; esac
  case "$STAY" in *" (waits on "*")") die "--stay ends in \"(waits on ...)\", as the line that names what the stay waits on does, so the sitting's entry would read it as that line; end it otherwise" ;; esac
  UNDONE="NOT STAYING — do NOT post the hand-back as a sitting that stays."
fi
if [ "$PR_ANSWER" = retire ]; then
  case "$RETIRE_KIND" in
    re-homed|folded|fixed-upstream|duplicate|not-needed) ;;
    *) die "--retire takes a kind: re-homed, folded, fixed-upstream, duplicate or not-needed (got '$RETIRE_KIND')" ;;
  esac
  [ "$RETIRE_KIND" = not-needed ] || [ -n "$SUCCESSOR" ] \
    || die "--retire $RETIRE_KIND requires --successor, the bead that carries the work now"
else
  [ -z "$SUCCESSOR" ] || die "--successor names a retired PR's successor, so it requires --retire"
fi
case "$PR_ANSWER" in
  rework|retire) ;;
  *) [ -z "$PR_PICK" ] || die "--pr-anchor names the open PR --rework or --retire acts on, so it requires one of them" ;;
esac
[ "${#CHECKS[@]}" -eq 0 ] || [ "$PR_ANSWER" = rework ] \
  || die "--check names a check the ruling's rework sends back, so it requires --rework"
[ "${#REWORK_WAITS[@]}" -eq 0 ] || [ "$PR_ANSWER" = rework ] \
  || die "--rework-waiting-on names a bead the ruling's rework waits on, so it requires --rework"
command -v jq >/dev/null 2>&1 || die "jq is required"
command -v gc >/dev/null 2>&1 || die "gc is required"

# The conversation's own row names its subject, its holder and the gates it
# answers, and its edges keep a reply onto a gate in another store.
CONV_ROW=$(gc bd list --id "$CONVERSATION" --all --json 2>/dev/null | grep -av '^gc bd:' | scrub \
  | jq -ce --arg c "$CONVERSATION" 'if type == "array" then (map(objects | select((.id // "") == $c)) | first // empty) else error("unread") end' 2>/dev/null)
[ -n "$CONV_ROW" ] || stopped "conversation $CONVERSATION could not be read, and its row names the subject and the gates this sign-off answers; nothing was written"
# What the sign-off reads off that row, in one jq: whether it is a conversation,
# the bead it tracks, its status and holder, and the gates it replies to, one id
# a line. Each reads as `jq -r` prints it, less the newlines that end it, and
# with an object or array in compact form.
IS_CONVERSATION=""; TRACKED=""; CONV_STATUS=""; HOLDER=""; REPLIES=""
eval "$(printf '%s' "$CONV_ROW" | jq -r "$CONVERSATION_JQ"'
  def field($name; f):
    "\($name)=\([try (f | if type == "string" then . else tojson end) catch ""] | join("\n") | sub("\n+\\z"; "") | @sh)";
  field("IS_CONVERSATION"; conversation),
  field("TRACKED"; conversation_subjects[0]),
  field("CONV_STATUS"; (.status // "") | ascii_downcase),
  field("HOLDER"; (.assignee // "") | tostring),
  field("REPLIES"; [ .dependencies[]? | objects
    | select(((.type // .dependency_type) // "") == "replies-to")
    | ((.depends_on_id // .id) // "") | select(. != "") ] | unique | .[])' 2>/dev/null)"
[ "$IS_CONVERSATION" = true ] \
  || die "$CONVERSATION is not a conversation (a task that tracks one bead, assigned to human or to the alias that names its id); nothing was written"
if [ -n "$SUBJECT" ] && [ "$SUBJECT" != "$TRACKED" ]; then
  die "--subject $SUBJECT is not the bead conversation $CONVERSATION tracks ($TRACKED), and its record goes on that bead alone; nothing was written"
fi
SUBJECT="$TRACKED"
# A --waiting-on never names the subject, which waits on nothing of its own. A
# ruling whose work is the subject itself, sent on a formula or taking its
# recommendation, signs off with --no-wait, and a stay comes back for the
# subject through its gate, whose await id names it with no edge.
case " $WAIT_IDS " in
  *" $SUBJECT "*)
    [ -z "$STAY" ] \
      || die "--waiting-on $SUBJECT names the subject itself, which waits on nothing of its own; nothing was written. A ruling that sends the subject itself as the work, or takes its recommendation, signs off with --no-wait, and the stay comes back for the subject through its gate: --accept files it once the dispatch lands, and a sitting that sends the subject itself files it first with gctk gate create --type $STAY_GATE_TYPE --await-id $SUBJECT --blocks $CONVERSATION"
    die "--waiting-on $SUBJECT names the subject itself, which waits on nothing of its own; nothing was written. A ruling that sends the subject itself as the work, or takes its recommendation, signs off with --no-wait" ;;
esac
for g in "${LEAVE[@]+"${LEAVE[@]}"}"; do
  printf '%s\n' "$REPLIES" | grep -qxF -- "$g" \
    || die "--leave $g names a gate conversation $CONVERSATION does not reply to; nothing was written"
done
for g in "${ANSWER_GATES[@]+"${ANSWER_GATES[@]}"}"; do
  printf '%s\n' "$REPLIES" | grep -qxF -- "$g" \
    || die "--answer $g names a gate conversation $CONVERSATION does not reply to; add the reply first, then re-run. Nothing was written"
done
[ "$PR_ANSWER" != retire ] || [ -n "$SUCCESSOR" ] || SUCCESSOR="$CONVERSATION"
# Each gate the conversation replies to, read now: a gate that does not read
# could be one still open, so the sign-off stops before it writes anything.
# GATES_JSON is the array of their rows, each the one line show_row prints.
GATES_JSON=""
for g in $REPLIES; do
  GROW=$(show_row "$g") || stopped "gate $g, which conversation $CONVERSATION replies to, could not be read; nothing was written"
  GATES_JSON="${GATES_JSON:+$GATES_JSON,}$GROW"
done
GATES_JSON="[$GATES_JSON]"
# The gates the ruling answers: those --answer names, or else each one the
# conversation replies to. Step 3 skips the ones --leave names, and resolves the
# rest with ANSWER.
TO_ANSWER=""
ANSWER=""
if [ "$RULED" = yes ]; then
  if [ -n "$ANSWERING" ]; then TO_ANSWER="${ANSWER_GATES[*]}"; else TO_ANSWER="$REPLIES"; fi
  case "$RULING" in ruled:*) ANSWER="$RULING" ;; *) ANSWER="ruled: $RULING" ;; esac
fi
# A ruling that changes what an open PR's branch must contain is demand on that
# PR, and nothing but --rework turns it into demand: unfiled, the ruling lands
# only in notes nothing reads, and the PR keeps reading ready against a head the
# ruling has outdated. A ruling that the PR will not land must close it before
# any gate it answers releases the merge, or an approved PR lands first. Only
# the sitting knows a ruling's consequence, so a ruling must answer the question
# for each open PR it reaches: the subject when it is one, the PR whose merge
# the conversation holds, and each bead that owns an open PR (open_pr_row) that a
# human gate the ruling answers releases, such as an epic member whose gate the
# epic's sitting answers, or the other PR behind a gate about two. A
# conversation about an open PR holds its merge through the anchor's blocks
# edge onto the conversation (gc-helm.sh, conversation_hold_merge), so the
# beads that depend on the conversation are that PR's anchor, which a
# conversation on the PR's review reaches through nothing else. The edge
# stays once the conversation closes, so a re-run reaches the same PR. Such a
# gate is one still open, or one this ruling's own
# answer has closed: an attempt that stopped after resolving it had already
# acted on what it released, and the re-run it asks for must act on the same PR
# rather than fall back to the subject. What each such gate releases is read
# here, with the other reads. A listing of a gate's beads, or the row of a bead
# it releases, that does not read could hide an open PR, so the sign-off stops
# before it writes anything, and a subject that will not read cannot be told
# from an open PR either.
PR_ANCHORS=()
GATE_WAITERS='{}'
# open_pr_row <row> — 0 when the row's bead owns an open PR: merge_result
# pull_request_pending or pull_request_head_changed on Gas Town's pending
# record.
open_pr_row() {
  case "$(printf '%s' "$1" | jq -r '.metadata.merge_result // ""' 2>/dev/null)" in
    pull_request_pending|pull_request_head_changed) return 0 ;;
  esac
  return 1
}
reaches_pr() { # <bead> — 0 when the ruling already reaches it as an open PR
  local p
  for p in "${PR_ANCHORS[@]+"${PR_ANCHORS[@]}"}"; do [ "$p" = "$1" ] && return 0; done
  return 1
}
if [ "$RULED" = yes ]; then
  if ! SUBJECT_ROW=$(show_row "$SUBJECT"); then
    [ -n "$PR_ANSWER" ] || die "could not read $SUBJECT to tell whether it is an open PR; nothing was written. Re-run with --rework, --no-rework or --retire <kind>"
    stopped "could not read $SUBJECT to tell whether it is an open PR, which decides the PR the ruling's answer acts on; nothing was written"
  fi
  open_pr_row "$SUBJECT_ROW" && PR_ANCHORS+=("$SUBJECT")
  HELD=$(gc bd dep list "$CONVERSATION" --direction=up --type blocks --json 2>/dev/null | grep -av '^gc bd:' | scrub \
    | jq -ce 'if type == "array" then [ .[] | objects ] else error("unread") end' 2>/dev/null) \
    || stopped "the beads that depend on conversation $CONVERSATION could not be read, and an open PR whose merge it holds could be among them; nothing was written"
  for b in $(printf '%s' "$HELD" | jq -r '.[] | select(((.status // "") | tostring | ascii_downcase) != "closed") | (.id // "") | select(. != "")'); do
    reaches_pr "$b" && continue
    BROW=$(show_row "$b") \
      || stopped "$b, which depends on conversation $CONVERSATION, could not be read to tell whether it is an open PR whose merge the conversation holds; nothing was written"
    open_pr_row "$BROW" && PR_ANCHORS+=("$b")
  done
  for g in $TO_ANSWER; do
    printf '%s\n' "${LEAVE[@]+"${LEAVE[@]}"}" | grep -qxF -- "$g" && continue
    printf '%s' "$GATES_JSON" | jq -e --arg g "$g" --arg a "$ANSWER" "$HUMAN_GATE_JQ"'any(.[]; .id == $g
        and (open_human_gate("") or (human_gate and (.close_reason // "") == $a)))' >/dev/null 2>&1 || continue
    WAITERS=$(gc bd dep list "$g" --direction=up --type blocks --json 2>/dev/null | grep -av '^gc bd:' | scrub \
      | jq -ce 'if type == "array" then [ .[] | objects ] else error("unread") end' 2>/dev/null) \
      || stopped "the beads that wait on gate $g could not be read, and answering it releases them, so an open PR among them could not be told; nothing was written"
    GATE_WAITERS=$(printf '%s' "$GATE_WAITERS" | jq -c --arg g "$g" --argjson w "$WAITERS" '. + {($g): [ $w[] | (.id // "") | select(. != "") ]}')
    for b in $(printf '%s' "$WAITERS" | jq -r --arg s "$SUBJECT" '.[]
        | select(((.status // "") | tostring | ascii_downcase) != "closed")
        | (.id // "") | select(. != "" and . != $s)'); do
      reaches_pr "$b" && continue
      BROW=$(show_row "$b") \
        || stopped "$b, which gate $g releases, could not be read to tell whether it is an open PR; nothing was written"
      open_pr_row "$BROW" && PR_ANCHORS+=("$b")
    done
  done
fi
PR_LIST="${PR_ANCHORS[*]+"${PR_ANCHORS[*]}"}"
if [ "$RULED" = yes ] && [ -z "$PR_ANSWER" ] && [ -n "$PR_LIST" ]; then
  [ "$PR_LIST" != "$SUBJECT" ] \
    || die "$SUBJECT is an open PR, so a ruling on it must say what it does to the PR; nothing was written. Re-run with --rework to file the rework its branch needs, --no-rework if the branch stands, or --retire <kind> if the PR will not land"
  die "this ruling reaches $PR_LIST, each an open PR, as its subject, as the PR whose merge this conversation holds, or as a bead a gate it answers releases, so it must say what it does to each open PR; nothing was written. Re-run with --rework to file the rework a branch needs, --no-rework if the branch stands, or --retire <kind> if the PR will not land, and with --pr-anchor <bead> to name the one --rework or --retire acts on when it reaches more than one"
fi
# --rework and --retire act on one open PR: the one the ruling reaches, the one
# --pr-anchor names when it reaches more than one, or else the subject, which
# converse-rework.sh and pr-dispose.sh refuse unless it is an open PR. One
# sign-off files one rework, so each other open PR the ruling reaches stands
# under it, as --no-rework says of every one.
#
# The PR a ruling's rework or retirement acts on is recorded on the conversation
# (gc.ruling_consequence, keyed by the ruling's answer) before it acts, because
# what it acts on can close in between: the retired PR's closer, the landing
# order, consummates a retirement by closing its anchor, and a closed bead is
# no open PR the ruling reaches. A re-run of the same ruling
# with the same answer recovers that PR from the record, so it never falls back
# to the subject or acts on another PR, and a recorded PR that reads closed has
# nothing left for the answer to do. A re-run that answers differently is a new
# answer, and the record does not bind it.
#
# A rework's record also names the rework it filed, the ask converse-rework.sh
# reports, so a re-run reads this ruling's rework from the record. A recorded
# rework that has closed is this ruling's rework done: the re-run files
# nothing. A stop after the ask is filed and before its record lands leaves the
# record without it, and the re-run sends the ruling to
# converse-rework.sh again, which finds that ask by its source and reason, open
# or closed, and files nothing, so the re-run records it then.
# rework_of($c): whether a `gc bd show` row is conversation $c's rework: the
# ask its ruling filed for the PR's review run, whose discovered-from edge names
# it (gctk review ask --source).
REWORK_OF_JQ='def rework_of($c):
  any((.dependencies // [])[]?; ((.id // .depends_on_id // "") == $c) and ((.dependency_type // .type // "") == "discovered-from"));'
CONSEQUENCE_JQ='def consequences: ((.metadata // {})["gc.ruling_consequence"] // {})
  | (if type == "string" then (fromjson? // {}) else . end) | if type == "object" then . else {} end;'
RECORDED_ON=""
RECORDED_CHILD=""
case "$PR_ANSWER" in
  rework|retire)
    RECORDED_ON=$(printf '%s' "$CONV_ROW" | jq -r --arg a "$ANSWER" --arg act "$PR_ANSWER" "$CONSEQUENCE_JQ"'
      consequences | .[$a] // {} | select(((.act // "") | tostring) == $act) | (.anchor // "") | tostring' 2>/dev/null)
    RECORDED_CHILD=$(printf '%s' "$CONV_ROW" | jq -r --arg a "$ANSWER" --arg act "$PR_ANSWER" "$CONSEQUENCE_JQ"'
      consequences | .[$a] // {} | select(((.act // "") | tostring) == $act) | (.child // "") | tostring' 2>/dev/null) ;;
esac
PR_TARGET=""
TARGET_CLOSED=""
CHILD_CLOSED=""
STANDS=()
case "$PR_ANSWER" in
  rework|retire)
    if [ -n "$PR_PICK" ]; then
      reaches_pr "$PR_PICK" || [ "$PR_PICK" = "$RECORDED_ON" ] \
        || die "--pr-anchor $PR_PICK is no open PR this ruling reaches (${PR_LIST:-none}); nothing was written"
      PR_TARGET="$PR_PICK"
    elif [ -n "$RECORDED_ON" ]; then
      PR_TARGET="$RECORDED_ON"
      echo "an earlier attempt of this ruling recorded $PR_TARGET as the PR its --$PR_ANSWER acts on; acting on it again"
    elif [ "${#PR_ANCHORS[@]}" -gt 1 ]; then
      die "this ruling reaches more than one open PR ($PR_LIST), and --$PR_ANSWER acts on one; nothing was written. Name it with --pr-anchor <bead>, and each other one stands under this ruling. A conversation files one live rework, so a PR whose own branch must change or which must retire as well takes a ruling of its own: leave the gate that releases it owed, with --leave or out of --answer, until that ruling is carried out"
    else
      PR_TARGET="${PR_ANCHORS[0]:-$SUBJECT}"
    fi
    for p in "${PR_ANCHORS[@]+"${PR_ANCHORS[@]}"}"; do [ "$p" = "$PR_TARGET" ] || STANDS+=("$p"); done
    if [ -n "$RECORDED_ON" ] && [ "$PR_TARGET" = "$RECORDED_ON" ]; then
      TROW=$(show_row "$PR_TARGET") \
        || stopped "$PR_TARGET, the PR an earlier attempt of this ruling recorded for its --$PR_ANSWER, could not be read to tell whether it is still open; nothing was written"
      [ "$(printf '%s' "$TROW" | jq -r '(.status // "") | ascii_downcase')" = closed ] && TARGET_CLOSED=yes
      # The recorded rework matters while its PR is open, which it would rework
      # again.
      if [ -n "$RECORDED_CHILD" ] && [ -z "$TARGET_CLOSED" ]; then
        CHROW=$(show_row "$RECORDED_CHILD") \
          || stopped "$RECORDED_CHILD, the rework an earlier attempt of this ruling filed on $PR_TARGET, could not be read to tell whether it has closed; nothing was written"
        printf '%s' "$CHROW" | jq -e --arg c "$CONVERSATION" "$REWORK_OF_JQ"'rework_of($c)' >/dev/null 2>&1 \
          || stopped "$RECORDED_CHILD, which the record on conversation $CONVERSATION names as this ruling's rework on $PR_TARGET, does not read as this conversation's rework; nothing was written"
        [ "$(printf '%s' "$CHROW" | jq -r '(.status // "") | ascii_downcase')" = closed ] && CHILD_CLOSED=yes
        # The rework an earlier attempt filed stands for a re-run on an open PR
        # only when it waits on each bead --rework-waiting-on names, by its own
        # blocks edge, since a run can take it, or may have, before that work
        # lands.
        LACKS=""
        for ((i = 1; i < ${#REWORK_WAITS[@]}; i += 2)); do
          printf '%s' "$CHROW" | jq -e --arg w "${REWORK_WAITS[$i]}" 'any((.dependencies // [])[]?;
              ((.id // .depends_on_id // "") == $w) and ((.dependency_type // .type // "") == "blocks"))' >/dev/null 2>&1 \
            || LACKS="${LACKS:+$LACKS or }${REWORK_WAITS[$i]}"
        done
        if [ -n "$LACKS" ] && [ -n "$CHILD_CLOSED" ]; then
          stopped "$RECORDED_CHILD, the rework an earlier attempt of this ruling filed on $PR_TARGET, closed without waiting on $LACKS, so a run may have worked it before that work landed; nothing was written. Re-run without --rework-waiting-on to sign off on the rework as it ran, or raise it in the thread if it must run again once that work lands"
        elif [ -n "$LACKS" ]; then
          stopped "$RECORDED_CHILD, the rework an earlier attempt of this ruling filed on $PR_TARGET, is open and does not wait on $LACKS, so a run can take it before that work lands; nothing was written. Re-run without --rework-waiting-on to send the rework without that wait, or raise it in the thread"
        fi
      fi
    fi ;;
  no-rework)
    STANDS=("${PR_ANCHORS[@]+"${PR_ANCHORS[@]}"}")
    [ "${#STANDS[@]}" -gt 0 ] || STANDS=("$SUBJECT") ;;
esac
# The rework or the retirement acts in the rig of the PR it acts on, which can
# be another rig than the conversation's when a gate in another store releases
# it. converse-rework.sh reads the anchor and files its ask in that rig's
# store, and pr-dispose.sh reads the anchor there. So the consequence
# runs with GC_RIG, GC_RIG_ROOT and the working directory all pinned to that
# rig, resolved from the PR's id prefix by bead-store.sh, the one resolver of
# a bead's store. The conversation stays the rework's provenance.
TARGET_RIG=""
TARGET_PATH=""
if [ -n "$PR_TARGET" ] && [ -z "$TARGET_CLOSED" ]; then
  BS=$(pack_script bead-store.sh) \
    || stopped "no bead-store.sh beside $0, so the rig that holds $PR_TARGET, where its --$PR_ANSWER acts, could not be resolved; nothing was written"
  TARGET_RIG=$("$BS" "$PR_TARGET" 2>/dev/null) && TARGET_PATH=$("$BS" --path "$PR_TARGET" 2>/dev/null) && [ -d "$TARGET_PATH" ] \
    || stopped "the rig that holds $PR_TARGET could not be resolved from its id ('bead-store.sh $PR_TARGET' says why), and its --$PR_ANSWER acts in that rig's store, pool and checkout; nothing was written"
fi
# in_target_rig <cmd> [args...] — run <cmd> in the rig of the PR the
# consequence acts on.
in_target_rig() { ( cd "$TARGET_PATH" && GC_RIG="$TARGET_RIG" GC_RIG_ROOT="$TARGET_PATH" "$@" ); }
# --accept takes the subject's recommendation through the question it names,
# under any situation key, an open human gate that holds the subject. The
# question must be one the ruling answers, so the conversation's reply on it
# records which conversation took it up. Step 3 leaves it, and step 4 hands it
# to gctk bead accept, the one writer that starts a recommendation. The sign-off
# reads the recommendation through Accept's dry run, which answers what Accept
# would do once the ruling's other answers land, so a hold the ruling does not
# answer refuses the take here, before any write, rather than after step 3 has
# answered the others. A question another answer closed first is step 4's to
# report, as the answer that stands, whether it closed before this read or
# while the sign-off runs. A recommendation an earlier attempt's Accept took is
# gone from the subject, and its question, a gate that holds the subject,
# carries Accept's answer, so a re-run that finds that answer on such a
# question the ruling answers goes on. A dry run that names no carries_on cannot
# say whether the yes carries the subject on, so the sign-off takes it as one it
# could not read.
REC_GATE=""
REC_CARRIES_ON=""
REC_AFTER_YES=""
REC_TAKEN=""
if [ -n "$ACCEPT" ]; then
  ANSWERED_GATES=""
  for g in $TO_ANSWER; do
    printf '%s\n' "${LEAVE[@]+"${LEAVE[@]}"}" | grep -qxF -- "$g" && continue
    ANSWERED_GATES="${ANSWERED_GATES:+$ANSWERED_GATES }$g"
  done
  ANSWERING_ARGS=()
  for g in $ANSWERED_GATES; do ANSWERING_ARGS+=(--answering "$g"); done
  [ -x "$GCTK" ] \
    || stopped "no gctk binary at '$GCTK' (GCTK_BIN names one, or GC_CITY_PATH the city whose build it is), so $SUBJECT's recommendation cannot be read; nothing was written"
  OFFER=$(GCTK_SCRIPTS_DIR="$HERE" "$GCTK" bead accept "$SUBJECT" --dry-run "${ANSWERING_ARGS[@]+"${ANSWERING_ARGS[@]}"}" 2>/dev/null | scrub)
  printf '%s' "$OFFER" | jq -e 'type == "object"' >/dev/null 2>&1 \
    || stopped "$SUBJECT's recommendation could not be read (gctk bead accept $SUBJECT --dry-run says why), and it is taken only through its own question; nothing was written"
  printf '%s' "$OFFER" | jq -e 'has("carries_on")' >/dev/null 2>&1 \
    || stopped "$SUBJECT's recommendation could not be read: gctk bead accept $SUBJECT --dry-run names no carries_on, so it cannot say whether the yes carries $SUBJECT on, and the gctk at $GCTK is older than this script; nothing was written"
  REC_GATE=$(printf '%s' "$OFFER" | jq -r '(.recommendation // {}).question // ""')
  REC_CARRIES_ON=$(printf '%s' "$OFFER" | jq -r '.carries_on')
  REC_AFTER_YES=$(printf '%s' "$OFFER" | jq -r '.after_yes // ""')
  if [ -z "$REC_GATE" ]; then
    for g in $ANSWERED_GATES; do
      WHY=$(printf '%s' "$GATES_JSON" | jq -r --arg g "$g" 'map(select(.id == $g)) | .[0].close_reason // ""')
      accept_answer "$WHY" || continue
      printf '%s' "$SUBJECT_ROW" | jq -e --arg g "$g" 'any((.dependencies // [])[]?;
          ((.id // .depends_on_id // "") == $g) and ((.dependency_type // .type // "") == "blocks"))' >/dev/null 2>&1 \
        || continue
      REC_TAKEN="$g"
      break
    done
    [ -n "$REC_TAKEN" ] \
      || die "--accept takes $SUBJECT's recommendation, and $SUBJECT carries none; nothing was written. Answer its question without --accept"
  else
    case " $ANSWERED_GATES " in
      *" $REC_GATE "*) ;;
      *) die "--accept takes $SUBJECT's recommendation by answering its question $REC_GATE, which this ruling does not answer, and the sign-off answers no gate its conversation does not reply to; nothing was written. Reply to it${ANSWERING:+ and name it with --answer}, then re-run" ;;
    esac
    if [ "$(printf '%s' "$OFFER" | jq -r '.question // ""')" != answered ]; then
      # The ruling's own wait holds the subject once its headline lands, which
      # the read above cannot see yet, and a yes that carries the subject on is
      # made only once nothing but its question holds the subject.
      [ "$REC_CARRIES_ON" != true ] || [ -z "$WAIT_IDS" ] \
        || die "A yes to $SUBJECT's recommendation ${REC_AFTER_YES:-carries it on}, which Accept does only once nothing but its question holds $SUBJECT, and this ruling leaves $SUBJECT waiting on $WAIT_IDS; nothing was written. Leave the question owed with --leave $REC_GATE and without --accept, and its Accept is offered once that work lands"
      printf '%s' "$OFFER" | jq -e '.takes == true' >/dev/null 2>&1 \
        || die "Accept would not take $SUBJECT's recommendation: $(printf '%s' "$OFFER" | jq -r '.refused // "it gave no reason"'); nothing was written. Answer each gate that holds $SUBJECT in the same ruling once the operator rules on it, or sign off without --accept and with --leave $REC_GATE. The question then stays on the operator's page, and once nothing else holds $SUBJECT, the board's Accept or the sitting that answers it takes the recommendation"
    fi
  fi
fi
# The subject's validating closer. A ruling that leaves the subject waiting on
# work arms it, so the subject is checked and closed once that work lands. Work
# is a wait in the subject's own store that is no gate: a gate is what a person
# owes, and a wait in another store is no edge, which the headline refuses. Each
# wait is read here, with the other reads, because one that does not read could
# be work. Something else sends the subject on once its wait clears when it is
# an epic, whose members carry it, or an anchor (a merge_result), which the
# refinery closes on its merge, and when it is assigned, has a dispatch path (a
# route, or an arm of another dispatch, as dispatch-path.sh defines one), or is
# at a status other than open, which is set deliberately. Then no closer is
# armed. Taking the subject's recommendation is not one of them: above, the
# sign-off refuses a take whose yes carries the subject on (the dry run's
# carries_on) when the ruling leaves the subject waiting on work, and any other
# yes leaves the subject's next step to its own wait. The closer's own arm is no
# other dispatch path. A closer an earlier attempt armed is this one, so a
# re-run arms it no second time. Once the arm has sent the closer, the arm is
# gone, so a ruling made while the closer's run works the subject arms it again.
# Gas City refuses that second launch while the run is live.
CLOSER_WAITS=""
CLOSER_RIG=""
CLOSER_PATH=""
CLOSER_ARMED=""
if [ "$RULED" = yes ]; then
  for w in $WAIT_IDS; do
    [ "$w" != "$SUBJECT" ] && [ "${w%%-*}" = "${SUBJECT%%-*}" ] || continue
    WROW=$(show_row "$w") \
      || stopped "$w, which this ruling leaves $SUBJECT waiting on, could not be read to tell whether it is work whose landing $SUBJECT's validating closer checks; nothing was written"
    printf '%s' "$WROW" | jq -e '(.issue_type // "") == "gate"' >/dev/null 2>&1 \
      || CLOSER_WAITS="${CLOSER_WAITS:+$CLOSER_WAITS }$w"
  done
fi
if [ -n "$CLOSER_WAITS" ]; then
  ELSEWHERE=$(printf '%s' "$SUBJECT_ROW" | jq -r "$DISPATCH_PATH_JQ"'(.metadata // {}) as $m
    | def v($k): ($m[$k] // "") | tostring;
    (if v("gc.dispatch_when_ready_args") | contains("mol-validate-close")
       then .metadata |= del(.["gc.dispatch_when_ready"]) else . end) as $other
    | ($other.metadata // {}) as $o
    | if (.issue_type // "") == "epic" then "is an epic, whose members carry it"
    elif v("merge_result") != "" then "is an anchor (merge_result=\(v("merge_result"))), which the refinery closes on its merge"
    elif ((.assignee // "") | tostring) != "" then "is assigned to \(.assignee), whose hook offers it once its wait clears"
    elif ($other | has_dispatch_path)
      then "has a dispatch path (\([ dispatch_path_keys[] as $k | select({metadata: {($k): $o[$k]}} | has_dispatch_path) | "\($k)=\($o[$k])" ] | join(", "))), which sends it on once its wait clears"
    elif ((.status // "") | ascii_downcase) != "open" then "is \(.status // "of no status"), which is set deliberately"
    else "" end' 2>/dev/null) \
    || stopped "$SUBJECT could not be read to tell whether anything but its validating closer sends it on once its work lands; nothing was written"
  if [ -n "$ELSEWHERE" ]; then
    [ -z "$CLOSE_BRIEF" ] \
      || die "--close-brief arms $SUBJECT's validating closer, and $SUBJECT $ELSEWHERE, so no closer is armed for it; nothing was written. Drop --close-brief to leave it to that, or, when the ruling sends it to the closer instead, withdraw that first (the converse-settle step's block) and re-run"
    echo "no validating closer is armed for $SUBJECT: it $ELSEWHERE"
    CLOSER_WAITS=""
  else
    # The closer runs in the subject's own rig: its pool claims the sling, and
    # its deferred-dispatch pass sends the arm from its store. The rig map names
    # that rig from the subject's prefix. The city's own store has no polecat
    # pool and no such pass, so a person closes a subject there.
    rig_map \
      || stopped "$RIG_MAP_ERR, so the rig whose pool runs $SUBJECT's validating closer could not be resolved; nothing was written"
    CLOSER_ROW=$(rig_row "${SUBJECT%%-*}")
    [ -n "$CLOSER_ROW" ] \
      || stopped "no one rig in the rig map carries the prefix ${SUBJECT%%-*}, so the rig whose pool runs $SUBJECT's validating closer could not be resolved; nothing was written"
    if printf '%s' "$CLOSER_ROW" | jq -e '.hq == true' >/dev/null 2>&1; then
      die "$SUBJECT is in the city's own store, where no polecat pool runs a validating closer, so nothing would check it once $CLOSER_WAITS lands; nothing was written. A person closes it then: file a human gate on $SUBJECT that asks them to close it once $CLOSER_WAITS lands (the waits skill, \"Wait on a person\"), and sign off with --waiting-on <that gate> in place of --waiting-on $CLOSER_WAITS, and no --close-brief"
    fi
    [ -n "$CLOSE_BRIEF" ] \
      || die "this ruling leaves $SUBJECT waiting on work ($CLOSER_WAITS), and nothing else sends it on once that work lands, so the sign-off arms its validating closer, which checks a close brief against what landed; nothing was written. Re-run with --close-brief \"<what that work's landing settles on $SUBJECT, and what to check once it has>\""
    CLOSER_RIG=$(printf '%s' "$CLOSER_ROW" | jq -r '.name // "" | tostring')
    CLOSER_PATH=$(printf '%s' "$CLOSER_ROW" | jq -r '.path // "" | tostring')
    [ -n "$CLOSER_RIG" ] && [ -n "$CLOSER_PATH" ] \
      || stopped "the rig map names no rig and path for the prefix ${SUBJECT%%-*}, so the rig whose pool runs $SUBJECT's validating closer could not be resolved; nothing was written"
    printf '%s' "$SUBJECT_ROW" | jq -e '((.metadata // {})["gc.dispatch_when_ready_args"] // "") | tostring | contains("mol-validate-close")' >/dev/null 2>&1 \
      && CLOSER_ARMED=yes
  fi
fi
[ -z "$CLOSE_BRIEF" ] || [ -n "$CLOSER_RIG" ] \
  || die "--close-brief is the claim $SUBJECT's validating closer checks once the work it waits on lands, and none of --waiting-on${WAIT_IDS:+ ($WAIT_IDS)} is work in $SUBJECT's own store that it waits on, a bead that is no gate and no member of $SUBJECT, so no closer is armed; nothing was written. Drop --close-brief"
# The ruling also goes into the subject's notes, under a `## Ruled` heading that
# names the conversation, because a worker's opening read prints the subject's
# notes and description and no gate it answers. gctk bead note writes it in the
# store gc routes the subject to, the city's own included. A block under this
# conversation's heading whose first lines are this ruling is one an earlier
# attempt wrote, whatever was appended after it since, so a re-run writes none
# again. The same words under another conversation's heading, or anywhere else,
# do not count.
RULED_TEXT=""
RULED_WRITTEN=""
if [ "$RULED" = yes ]; then
  RULED_TEXT="${ANSWER#ruled:}"
  RULED_TEXT="${RULED_TEXT# }"
  printf '%s' "$SUBJECT_ROW" | jq -e --arg c "$CONVERSATION" --arg r "$RULED_TEXT" '
      def rtrim: sub("[[:space:]]+$"; "");
      ((.notes // "") | tostring | split("\n")) as $l
      | ($r | rtrim | split("\n") | map(rtrim)) as $want
      | [ range(0; $l | length) as $i
          | select(($l[$i] | startswith("## Ruled (")) and ($l[$i] | endswith(", conversation " + $c + ")")))
          | $l[$i + 1:$i + 1 + ($want | length)] | map(rtrim) ]
      | any(. == $want)' >/dev/null 2>&1 \
    && RULED_WRITTEN=yes
fi
[ -x "$GCTK" ] || stopped "no gctk binary at '$GCTK' (GCTK_BIN names one, or GC_CITY_PATH the city whose build it is), so the subject's headline cannot be written; nothing was written"

# pr_status <bead> — what `gctk pr status` says of the PR the bead owns, as one
# line of words: the status; then `owed` when its conditions name a missing
# approval, `stands` when they name none, or `untold` when the status carries no
# conditions, as one on the old record does; then the login of each account
# whose request for changes stands, which the conditions name only on the
# pending record. The call is stopped after 20 seconds, and one stopped that way
# exits non-zero, as one that failed does. A host with neither timeout tool
# makes no call and exits non-zero too, so every PR left standing reads as one
# whose status did not read: the sign-off exists to get a ruling's writes down,
# and an unbounded call ahead of them could hold them. Prints nothing when the
# status does not read.
pr_status() {
  local t
  [ -x "$GCTK" ] || return 1
  for t in timeout gtimeout; do
    command -v "$t" >/dev/null 2>&1 || continue
    "$t" -k 5 20 "$GCTK" pr status "$1" --json </dev/null 2>/dev/null | scrub | jq -er '
      select((.status | type) == "string" and .status != "")
      | [.status,
          (.conditions | if type != "array" then "untold"
            elif any(.[]; .kind == "approval") then "owed" else "stands" end)]
        + [.conditions | arrays | .[] | select(.kind == "changes-requested")
            | .value | strings | select(. != "")]
      | join(" ")' 2>/dev/null
    return
  done
  return 1
}
APPROVE_OWED=()
APPROVE_TELL=()
for p in "${STANDS[@]+"${STANDS[@]}"}"; do
  reaches_pr "$p" || continue
  PROW=$(show_row "$p") \
    || stopped "$p, an open PR this ruling leaves standing, could not be read to tell whether its merge still needs an Approve review; nothing was written"
  P_URL=$(printf '%s' "$PROW" | jq -r '.metadata.pr_url // .metadata.existing_pr // ""')
  P_NUM=$(printf '%s' "$PROW" | jq -r '.metadata.pr_number // "" | tostring')
  [ -n "$P_NUM" ] || P_NUM=$(printf '%s' "$P_URL" | sed -n 's#.*/pull/\([0-9][0-9]*\).*#\1#p')
  P_READ=$(pr_status "$p") || P_READ=""
  P_WORDS=()
  [ -z "$P_READ" ] || read -r -a P_WORDS <<<"$P_READ"
  case "${P_WORDS[0]:-}" in ""|needs-review) ;; *) continue ;; esac
  P_NAME="PR #$P_NUM"
  [ -n "$P_NUM" ] || P_NAME="$p's PR"
  if [ -z "${P_WORDS[0]:-}" ]; then
    APPROVE_OWED+=("$P_NAME")
    P_SAYS="The status of $P_NAME could not be read, so its merge may still need the operator's Approve review on GitHub, and this ruling does not count as one."
  elif [ "${P_WORDS[1]:-}" = stands ] && [ "${#P_WORDS[@]}" -gt 2 ]; then
    # An approval stands, and each request for changes the status names holds
    # the merge until its author approves or it is dismissed.
    P_SAYS="An approval stands on $P_NAME, and a request for changes from ${P_WORDS[2]} holds its merge until ${P_WORDS[2]} approves or the request is dismissed."
    for ((P_I = 3; P_I < ${#P_WORDS[@]}; P_I++)); do
      P_SAYS="$P_SAYS A request for changes from ${P_WORDS[$P_I]} also holds it until ${P_WORDS[$P_I]} approves or the request is dismissed."
    done
    P_SAYS="$P_SAYS This ruling does neither."
  else
    # No approval stands, or the status does not say whether one does, so the
    # Approve is asked. A request the status names beside it is the operator's
    # to replace only when it is their own.
    APPROVE_OWED+=("$P_NAME")
    P_SAYS="$P_NAME still needs the operator's Approve review on GitHub before it can merge, and this ruling does not count as one."
    for ((P_I = 2; P_I < ${#P_WORDS[@]}; P_I++)); do
      P_SAYS="$P_SAYS A request for changes from ${P_WORDS[$P_I]} also stands: the operator's Approve replaces it only if ${P_WORDS[$P_I]} is their own account, and otherwise it holds the merge until ${P_WORDS[$P_I]} approves or the request is dismissed."
    done
  fi
  APPROVE_TELL+=("$P_SAYS Tell them so in plain words${P_URL:+ and link it: $P_URL}")
done
APPROVE_CLAUSE=""
case "${#APPROVE_OWED[@]}" in
  0) ;;
  1) APPROVE_CLAUSE="${APPROVE_OWED[0]} still needs your Approve on GitHub" ;;
  *) APPROVE_CLAUSE="${#APPROVE_OWED[@]} PRs still need your Approve on GitHub" ;;
esac
[ -z "$APPROVE_CLAUSE" ] || OUTCOME="${OUTCOME%.}; $APPROVE_CLAUSE"
tell_approval() {
  local line
  for line in "${APPROVE_TELL[@]+"${APPROVE_TELL[@]}"}"; do echo "$line"; done
}

# take_recommendation — step 4: hand the recommendation's question to gctk
# bead accept, the one writer that starts a recommendation, and read back what
# it left. Accept exits 0 once it has answered the question and started the
# formula, or finished an acceptance an earlier Accept left. Any other exit is
# read off the question and the subject. An answer that reached the question
# first stands, as in step 3, and so does Accept's own answer once the
# recommendation is gone from the subject. Anything else stops the sign-off
# here, before the conversation closes, so a re-run takes the recommendation
# once Accept can.
take_recommendation() {
  local out rc row st why left
  if [ -n "$REC_TAKEN" ]; then
    echo "the recommendation was already taken: an Accept answered $REC_TAKEN${ACCEPT_VARS[*]:+. Its start keeps the vars it was made with, so the --var given here does not reach it}"
    return 0
  fi
  out=$(GCTK_SCRIPTS_DIR="$HERE" "$GCTK" bead accept "$REC_GATE" --conversation "$CONVERSATION" --reason "$RULING" \
    "${ACCEPT_VARS[@]+"${ACCEPT_VARS[@]}"}" 2>&1); rc=$?
  [ -z "$out" ] || printf '%s\n' "$out"
  if [ "$rc" -eq 0 ]; then
    echo "took the recommendation, through Accept${REC_AFTER_YES:+. After the yes: $REC_AFTER_YES}"
    record_action "Took the recommendation.${REC_AFTER_YES:+ After the yes: $REC_AFTER_YES.}"
    return 0
  fi
  row=$(show_row "$REC_GATE") \
    || stopped "gctk bead accept exited $rc, and its question $REC_GATE could not be read back to tell whether the recommendation was taken; the conversation is not closed"
  st=$(printf '%s' "$row" | jq -r '(.status // "") | ascii_downcase')
  why=$(printf '%s' "$row" | jq -r '.close_reason // ""')
  if [ "$st" = closed ] && ! accept_answer "$why"; then
    echo "another answer reached the recommendation's question first — $REC_GATE: \"$why\". The first answer stands, so the recommendation is not taken."
    return 0
  fi
  if [ "$st" = closed ]; then
    left=$(GCTK_SCRIPTS_DIR="$HERE" "$GCTK" bead accept "$SUBJECT" --dry-run 2>/dev/null | scrub)
    printf '%s' "$left" | jq -e 'type == "object"' >/dev/null 2>&1 \
      || stopped "gctk bead accept exited $rc after answering $REC_GATE, and $SUBJECT's recommendation could not be read back to tell whether that acceptance finished; the conversation is not closed. Re-run once the store answers, which finishes an acceptance Accept left unfinished without starting it twice"
    if [ "$(printf '%s' "$left" | jq -r '(.recommendation // {}).question // ""')" != "$REC_GATE" ]; then
      echo "the recommendation was already taken: an Accept answered $REC_GATE and cleared it${ACCEPT_VARS[*]:+. Its start keeps the vars it was made with, so the --var given here does not reach it}"
      return 0
    fi
  fi
  stopped "the recommendation was not taken: gctk bead accept exited $rc, and its output above says why${st:+, and its question $REC_GATE is $st}. The conversation is not closed. Repair what Accept names, then re-run, which finishes an acceptance Accept left unfinished without starting it twice"
}

# What a sitting that stays waits on, read now. A stay keeps the conversation
# for the sitting that holds it, so one in the operator's queue has none to
# stay. Its writes answer the conversation's gates and leave it open under its
# holder, so a call under any other alias is refused before the first of them,
# whether or not the stay files its own gate.
#
# It waits on one gctk:needs-review gate, read among the beads the
# conversation waits on. An open one is the gate the sitting filed for work
# it sent itself, and the stay keeps it. Otherwise the stay files one in step 5
# on the piece its own call sends: the PR --rework sends back, or else the
# subject --accept dispatches. gctk gate create refuses a piece in another store
# than the conversation's, so it is refused here, before a send lands under a
# stay that cannot file its gate. A call that sends neither has nothing to come
# back for, and is refused with the command that files the gate, or, when a
# gate the sitting filed has closed with no stay waiting on it, with word that
# its work is back.
STAY_ON=""
STAY_KEPT=""
STAY_FOR=""
STAY_PIECE=""
STAY_UNRETURNED=""
if [ -n "$STAY" ]; then
  if [ "$HOLDER" = human ] || { [ "$CONV_STATUS" != in_progress ] && [ "$CONV_STATUS" != open ]; }; then
    die "--stay keeps conversation $CONVERSATION open for the sitting that holds it, and it reads ${CONV_STATUS:-of no status} under ${HOLDER:-no one}; nothing was written"
  fi
  [ "${GC_ALIAS:-}" = "$HOLDER" ] \
    || die "--stay keeps conversation $CONVERSATION open for the sitting that holds it ($HOLDER), and this call runs under ${GC_ALIAS:-no alias}; nothing was written. Run it from that sitting"
  CONV_WAITS=$(gc bd dep list "$CONVERSATION" --type blocks --json 2>/dev/null | grep -av '^gc bd:' | scrub \
    | jq -ce 'if type == "array" then [ .[] | objects ] else error("unread") end' 2>/dev/null) \
    || stopped "the beads conversation $CONVERSATION waits on could not be read, to tell whether a gate the sitting filed holds it for its return; nothing was written"
  # An open gate, and the work it is for, its await id. On a re-run, the gate
  # can be the one this call filed before it stopped.
  STAY_KEPT=$(printf '%s' "$CONV_WAITS" | jq -r "$STAY_GATE_JQ"'[ .[] | select(open_stay_gate) | (.id // "") | tostring | select(. != "") ] | join(" ")')
  STAY_FOR=$(printf '%s' "$CONV_WAITS" | jq -r "$STAY_GATE_JQ"'[ .[] | select(open_stay_gate) | (.await_id // "") | tostring | select(. != "") ] | unique | join(" ")')
  # Each piece this call sends: the PR its rework sends back, then the subject
  # its acceptance dispatches.
  SENDS=""
  [ "$PR_ANSWER" != rework ] || SENDS="$PR_TARGET"
  [ -z "$ACCEPT" ] || [ "$SUBJECT" = "$SENDS" ] || SENDS="${SENDS:+$SENDS }$SUBJECT"
  if [ -z "$STAY_KEPT" ] && [ -n "$SENDS" ]; then
    STAY_PIECE="${SENDS%% *}"
    STAY_FOR="$STAY_PIECE"
    [ "${STAY_PIECE%%-*}" = "${CONVERSATION%%-*}" ] \
      || die "--stay would file its gate on $STAY_PIECE, which this ruling sends, and $STAY_PIECE is in another store than conversation $CONVERSATION, where a gate holds the conversation for nothing; nothing was written. A sitting whose work is in another rig ends at the hand-off: sign off without --stay"
  elif [ -z "$STAY_KEPT" ]; then
    # The row goes to jq on stdin, beside those beads, because its description
    # and notes can run past what the host lets one argument hold.
    BACK=$(printf '%s\n%s\n' "$CONV_WAITS" "$CONV_ROW" | jq -sr "$STAY_GATE_JQ"'.[1] as $conv
      | [ .[0][] | select(back_unstayed($conv)) ] | sort_by((.closed_at // "") | tostring) | last // empty
      | "\(.id // "") \(.await_id // "")\t\(.close_reason // "")"' 2>/dev/null) \
      || stopped "the beads conversation $CONVERSATION waits on could not be read against its record, to tell whether a gate the sitting filed has brought its work back; nothing was written"
    if [ -n "$BACK" ]; then
      BACK_WHY="${BACK#*$'\t'}"; BACK="${BACK%%$'\t'*}"
      die "--stay comes back for the work the sitting sent through the gate that holds conversation $CONVERSATION, and its gate ${BACK%% *} on ${BACK#* } has closed since the sitting filed it, with no stay waiting on it (${BACK_WHY:-no reason given}), so ${BACK#* } is back: carry out its return instead of staying; nothing was written"
    fi
    die "--stay comes back for one piece of work, through a $STAY_GATE_TYPE gate that holds conversation $CONVERSATION until the piece is back, and this call sends none (--rework or --accept) while the conversation waits on no open gate; nothing was written. File the gate on the work the sitting sent, then run this call again: gctk gate create --type $STAY_GATE_TYPE --await-id <work-bead-id> --blocks $CONVERSATION"
  fi
  # A piece this call sends that the stay does not come back for brings no
  # return of its own, which the stay says once it lands.
  for w in $SENDS; do
    case " $STAY_FOR " in
      *" $w "*) ;;
      *) STAY_UNRETURNED="${STAY_UNRETURNED:+$STAY_UNRETURNED }$w" ;;
    esac
  done
fi

# A stay records itself before anything else is written, as `staying: <text>`,
# which names nothing to wait on yet. Every later write of the stay follows it,
# so the sitting's entry reads a stay that stops anywhere as one, never as a
# hold that stands or as a sitting that held nothing, which would send it to
# frame the ruling again or to the premise re-check. A re-run keeps that line
# while it is newest, because the call that wrote it has not finished, and the
# re-run finishes it. A line that names what a stay waits on ends a call that
# reached step 5, this one run again or an earlier stay with the same text, and
# nothing in it says which: it names no ruling, and a stay does not know what it
# waits on until its sends have landed. Taken as this call's own, an earlier
# stay's line would leave a call that stops before step 5 reading as that
# stay's wait or return. So any other call records itself again, and step 5
# names what it waits on again, so a re-run of a stay that had named it
# writes those lines into the same record again.
if [ -n "$STAY" ]; then
  STAY_MARK="staying: $STAY"
  NEWEST_MARK=$(printf '%s' "$CONV_ROW" | jq -r '[ (.notes // "") | split("\n")[] | select(startswith("holding:") or startswith("staying:")) ] | last // ""')
  if [ "$NEWEST_MARK" != "$STAY_MARK" ]; then
    gc bd update "$CONVERSATION" --append-notes "$STAY_MARK" >/dev/null 2>&1 \
      || stopped "the store refused the staying: line that records the stay on conversation $CONVERSATION before its other writes; nothing was written"
  fi
fi

# 1. What the ruling does to an open PR. --rework files the fix unit a review
# verdict files, sourced by this conversation, and returns every review lane to
# unreviewed; the child's blocks edge holds the merge. --retire records the
# disposition and closes the PR, so there is nothing left to merge. Either one
# runs in the PR's own rig, after the record of the PR it acts on and before
# any gate this sitting answers is resolved. One that does not complete stops
# here with nothing else written, and a re-run adopts a child an earlier
# attempt filed, or finds the PR it closed.
CONSEQUENCE=""
# The PR the answer acts on is recorded first, so an attempt that stops at any
# later write leaves its re-run that PR to act on. A record the store refuses
# stops the sign-off with nothing else written, because the act on the PR
# cannot be undone.
if [ -n "$PR_TARGET" ] && [ "$RECORDED_ON" != "$PR_TARGET" ]; then
  RECORD=$(printf '%s' "$CONV_ROW" | jq -c --arg a "$ANSWER" --arg act "$PR_ANSWER" --arg t "$PR_TARGET" "$CONSEQUENCE_JQ"'
    consequences + {($a): {act: $act, anchor: $t}}' 2>/dev/null)
  [ -n "$RECORD" ] && gc bd update "$CONVERSATION" --set-metadata "gc.ruling_consequence=$RECORD" >/dev/null 2>&1 \
    || stopped "the PR this ruling's --$PR_ANSWER acts on ($PR_TARGET) could not be recorded on conversation $CONVERSATION (gc.ruling_consequence), and a re-run needs it once that PR closes; nothing else was written${STAY:+ but the staying: line that records the stay}"
fi
ACTING="$PR_ANSWER"
if [ -n "$TARGET_CLOSED" ]; then
  echo "$PR_TARGET, the PR an earlier attempt of this ruling recorded for its --$PR_ANSWER, reads closed, so the $PR_ANSWER has nothing left to act on"
  CONSEQUENCE="found $PR_TARGET closed, so the $PR_ANSWER had nothing left to act on"
  ACTING=""
elif [ -n "$CHILD_CLOSED" ]; then
  echo "$RECORDED_CHILD, the rework an earlier attempt of this ruling filed on $PR_TARGET, has closed, so the rework has nothing left to do"
  CONSEQUENCE="found the rework $RECORDED_CHILD closed, so the rework had nothing left to do"
  ACTING=""
fi
CHILD=""
case "$ACTING" in
  rework)
    CR=$(pack_script converse-rework.sh)
    if [ -z "$CR" ]; then
      PR_OUT="no converse-rework.sh beside $0"
    elif PR_OUT=$(in_target_rig "$CR" --anchor "$PR_TARGET" --ruling-bead "$CONVERSATION" --ruling "$RULING" ${CHECKS[@]+"${CHECKS[@]}"} ${REWORK_WAITS[@]+"${REWORK_WAITS[@]}"} 2>&1); then
      echo "$PR_OUT"
      CONSEQUENCE="filed ruling-driven rework on $PR_TARGET"
    fi
    if [ -z "$CONSEQUENCE" ]; then
      echo "REWORK NOT COMPLETE on $PR_TARGET: $PR_OUT"
      echo "Nothing else was written${STAY:+ but the staying: line that records the stay}: no headline, gate answer or close. $UNDONE"
      echo "Repair the cause and re-run. If $PR_TARGET is not an open PR, file the ruling's consequence as work, then re-run without --rework and with --waiting-on <that bead>. If it cannot be repaired, raise it in the thread."
      exit 1
    fi
    # The ask the writer names on its last line ("<ask> ask <filed|found>") is
    # recorded under the ruling before anything else is written, so a re-run
    # once it has closed finds it there. A refused record stops here, and a
    # re-run finds the ask again and records it.
    read -r CHILD _ <<EOF
$(printf '%s\n' "$PR_OUT" | tail -n 1)
EOF
    case "$CHILD" in -*|*-|*[!A-Za-z0-9._-]*) CHILD="" ;; *-*) ;; *) CHILD="" ;; esac
    if [ -n "$CHILD" ] && [ "$CHILD" != "$RECORDED_CHILD" ]; then
      RECORD=$(printf '%s' "$CONV_ROW" | jq -c --arg a "$ANSWER" --arg t "$PR_TARGET" --arg c "$CHILD" "$CONSEQUENCE_JQ"'
        consequences + {($a): {act: "rework", anchor: $t, child: $c}}' 2>/dev/null)
      [ -n "$RECORD" ] && gc bd update "$CONVERSATION" --set-metadata "gc.ruling_consequence=$RECORD" >/dev/null 2>&1 \
        || stopped "rework $CHILD is filed on $PR_TARGET, but the store refused its record on conversation $CONVERSATION (gc.ruling_consequence), which a re-run reads once $CHILD has closed so that it files no second rework; nothing else was written${STAY:+ but the staying: line that records the stay}. Re-run, which finds $CHILD again and records it"
    fi
    record_action "Sent $(pr_label "$PR_TARGET") back for rework." ;;
  retire)
    PD=$(pack_script pr-dispose.sh)
    if [ -z "$PD" ]; then
      PR_OUT="no pr-dispose.sh beside $0"
    elif PR_OUT=$(in_target_rig "$PD" --anchor "$PR_TARGET" --successor "$SUCCESSOR" --kind "$RETIRE_KIND" --note "$RULING" 2>&1); then
      echo "$PR_OUT"
      CONSEQUENCE="retired the PR of $PR_TARGET ($RETIRE_KIND, successor $SUCCESSOR)"
      record_action "Retired $(pr_label "$PR_TARGET")."
    fi
    if [ -z "$CONSEQUENCE" ]; then
      echo "RETIREMENT NOT COMPLETE on $PR_TARGET: $PR_OUT"
      echo "Nothing else was written${STAY:+ but the staying: line that records the stay}: no headline, gate answer or close, so each gate the conversation replies to still holds the merge. $UNDONE"
      echo "Repair the cause and re-run; pr-dispose.sh keeps a disposition an earlier attempt recorded and closes the PR it left open. If it cannot be repaired, raise it in the thread."
      exit 1
    fi ;;
esac
for p in "${STANDS[@]+"${STANDS[@]}"}"; do echo "the ruling leaves the branch of $p as it stands"; done

# 2. The headline. An ARRAY, not a string: this city runs zsh, which does not
# word-split an unquoted parameter, so "${WAIT[@]}" is what passes each flag as
# its own argument, and nothing when it is empty. The resolves, the release and
# the close below cannot be undone, so they wait on the takeaway's exit.
"$GCTK" bead takeaway "$SUBJECT" "$OUTCOME" --by converse "${WAIT[@]+"${WAIT[@]}"}" \
  || stopped "gctk bead takeaway did not finish on $SUBJECT, and its message above says which write it could not make${APPROVE_CLAUSE:+. It carries \"; $APPROVE_CLAUSE\" after --outcome, which counts toward the cap, so a shorter --outcome makes room}; no gate was resolved and the conversation is not closed"
# The subject's validating closer, once the headline's edges hold the subject
# on the work: first the close brief the closer checks, then its arm, then the
# lift of a hold that would keep the arm from sending it, all in the subject's
# own rig and all before any gate is answered, so a write that does not land
# stops the sign-off with every gate still open. A re-run finds the brief and
# the arm an earlier attempt wrote, and writes neither again.
# The closer checks the latest close brief in the subject's notes: the last
# `## Close brief (` heading and the lines after it, up to the next heading.
# The notes the arm's verbs append end it too: the arm's own note
# follows the brief, and the record's clearing follows that once the closer
# is sent. So the brief counts as written only when that heading is held on
# these same waits and its lines are this brief. The same words anywhere
# else, such as in an older brief or in a sitting's notes, do not count,
# because the closer would then check the older claim.
if [ -n "$CLOSER_RIG" ]; then
  if printf '%s' "$SUBJECT_ROW" | jq -e --arg b "$CLOSE_BRIEF" --arg w "$CLOSER_WAITS" '
      def rtrim: sub("[[:space:]]+$"; "");
      ((.notes // "") | tostring | split("\n")) as $l
      | ([ range(0; $l | length) | select($l[.] | startswith("## Close brief (")) ] | last) as $i
      | if $i == null then false
        else ([ range($i + 1; $l | length) | select($l[.] | startswith("## ") or startswith("deferred-dispatch: ")) ]
                | first // ($l | length)) as $end
          | ((($l[$i] | capture("^## Close brief \\(held on (?<w>[^ ]+), [^ ]+\\)$") | .w) // "")
              | split(",") | map(select(. != "")) | unique) == ($w | split(" ") | map(select(. != "")) | unique)
            and (($l[$i + 1:$end] | join("\n") | rtrim) == ($b | rtrim))
        end' >/dev/null 2>&1; then
    echo "$SUBJECT's latest close brief is already this one, held on $CLOSER_WAITS"
  else
    gc bd update "$SUBJECT" --db "$CLOSER_PATH/.beads" --append-notes "## Close brief (held on $(printf '%s' "$CLOSER_WAITS" | tr ' ' ','), $(date -u +%Y-%m-%dT%H:%M:%SZ))
$CLOSE_BRIEF" >/dev/null 2>&1 \
      || stopped "the store refused the close brief on $SUBJECT, which its validating closer checks, so the closer was not armed; the headline is written, no gate was resolved and the conversation is not closed"
  fi
  if [ -n "$CLOSER_ARMED" ]; then
    echo "$SUBJECT's validating closer is already armed"
  else
    [ -x "$GCTK" ] \
      || stopped "no gctk binary at '$GCTK' (GCTK_BIN names one, or GC_CITY_PATH the city whose build it is), so $SUBJECT's validating closer was not armed; the headline and the close brief are written, no gate was resolved and the conversation is not closed"
    # The closer's pool carries the binding the city imports the pack under,
    # which only the roster knows.
    CLOSER_POOL=$(GC_RIG="$CLOSER_RIG" "$HERE/resolve-route.sh" polecat) \
      || stopped "the roster names no one polecat pool in rig $CLOSER_RIG, and resolve-route.sh's message above says why, so $SUBJECT's validating closer was not armed; the headline and the close brief are written, no gate was resolved and the conversation is not closed"
    "$GCTK" bead arm "$SUBJECT" --db "$CLOSER_PATH/.beads" \
        --target "$CLOSER_POOL" --on mol-validate-close \
        --reason "waits for $CLOSER_WAITS, the work conversation $CONVERSATION's ruling sent; the validating closer checks it once that lands" \
      || stopped "$SUBJECT's validating closer was not armed, and gctk bead arm's message above says why; the headline and the close brief are written, no gate was resolved and the conversation is not closed"
  fi
  # A subject held for placement carries Gas City's hold:mayor, and the
  # deferred-dispatch pass sends no arm while a hold label holds its bead, so
  # the closer would never be sent. The ruling places the subject: it waits on
  # the work, and the closer is its next actor. So once the arm stands, the
  # sign-off lifts the hold in the subject's own rig, before any gate is
  # answered, in one write that removes each spelling of hold:mayor the subject
  # carries, because Gas City reads the label trimmed and in any case and bd
  # removes a label only by its exact text. The labels are read here, after
  # the arm, so the lift removes the spellings the subject carries now. A
  # re-run finds the brief and the arm, and lifts a hold an earlier attempt
  # could not.
  HOLD_ROW=$(show_row "$SUBJECT") \
    && HOLD_SP=$(printf '%s' "$HOLD_ROW" | jq -r "$DISPATCH_PATH_JQ"'dispatch_hold_spellings("hold:mayor")[]' 2>/dev/null) \
    || stopped "$SUBJECT's labels could not be read to tell whether hold:mayor keeps its validating closer from being sent; the headline, the close brief and the arm are written, no gate was resolved and the conversation is not closed"
  if [ -n "$HOLD_SP" ]; then
    HOLD_LIFT=()
    while IFS= read -r sp; do
      [ -z "$sp" ] || HOLD_LIFT+=(--remove-label "$sp")
    done <<EOF
$HOLD_SP
EOF
    gc bd update "$SUBJECT" --db "$CLOSER_PATH/.beads" "${HOLD_LIFT[@]}" >/dev/null 2>&1 \
      || stopped "the store refused the write that lifts hold:mayor from $SUBJECT, and the deferred-dispatch pass sends no arm while that label holds it, so its validating closer would never be sent; the headline, the close brief and the arm are written, no gate was resolved and the conversation is not closed. A re-run lifts it, and so does this write by hand: gc bd update $SUBJECT --db $(printf '%q' "$CLOSER_PATH/.beads")$(printf ' %q' "${HOLD_LIFT[@]}")"
    echo "lifted hold:mayor from $SUBJECT, so its validating closer is sent once $CLOSER_WAITS lands"
  fi
  record_action "Arranged the check that closes this once the work it waits on lands."
fi
# The ruling into the subject's notes, after the headline and the closer and
# before any gate is answered, so a note that does not land stops the sign-off
# with every gate still open.
if [ "$RULED" = yes ]; then
  if [ -n "$RULED_WRITTEN" ]; then
    echo "$SUBJECT's notes already carry this ruling under conversation $CONVERSATION"
  else
    "$GCTK" bead note "$SUBJECT" "## Ruled ($(date -u +%Y-%m-%dT%H:%M:%SZ), conversation $CONVERSATION)
$RULED_TEXT" >/dev/null \
      || stopped "gctk bead note did not land the ruling on $SUBJECT's notes, the record of it a worker's opening read prints, and its message above says why; the writes before it stand, no gate was resolved and the conversation is not closed"
  fi
fi

if [ "$RULED" = yes ]; then
  # 3. The gates the ruling answers: those --answer names, or else each one the
  # conversation replies to. A reply onto a bead that is no human gate holds
  # nothing to resolve. The recommendation's gate, when the ruling takes the
  # recommendation, is step 4's to answer through Accept.
  UNCLOSED=""
  for g in $TO_ANSWER; do
    [ "$g" != "$REC_GATE" ] || continue
    if printf '%s\n' "${LEAVE[@]+"${LEAVE[@]}"}" | grep -qxF -- "$g"; then
      echo "gate $g stays open and owed: the ruling leaves it, and this conversation's reply stays on it"
      continue
    fi
    GROW=$(printf '%s' "$GATES_JSON" | jq -c --arg g "$g" '.[] | select(.id == $g)')
    if ! printf '%s' "$GROW" | jq -e '(.issue_type // "") == "gate" and (.await_type // "") == "human"' >/dev/null 2>&1; then
      echo "$g, which conversation $CONVERSATION replies to, is no human gate; nothing to resolve there"
      continue
    fi
    if [ "$(printf '%s' "$GROW" | jq -r '(.status // "") | ascii_downcase')" = closed ]; then
      echo "gate $g was already cleared before this sign-off: \"$(printf '%s' "$GROW" | jq -r '.close_reason // ""')\". That answer stands."
      continue
    fi
    gc bd gate resolve "$g" --reason "$ANSWER" >/dev/null 2>&1 || true
    BACK=$(show_row "$g") || BACK=""
    BACK_STATUS=$(printf '%s' "$BACK" | jq -r '(.status // "") | ascii_downcase' 2>/dev/null)
    BACK_REASON=$(printf '%s' "$BACK" | jq -r '.close_reason // ""' 2>/dev/null)
    if [ "$BACK_STATUS" != closed ]; then
      echo "GATE $g DID NOT CLOSE — it still holds what waits on it"
      UNCLOSED="${UNCLOSED:+$UNCLOSED }$g"
    elif [ "$BACK_REASON" != "$ANSWER" ]; then
      echo "another answer reached gate $g first: \"$BACK_REASON\". The first answer stands, and this ruling is not its answer."
    else
      RELEASED=$(printf '%s' "$GATE_WAITERS" | jq -r --arg g "$g" '(.[$g] // []) | join(" ")')
      echo "resolved gate $g: $ANSWER${RELEASED:+ (it held $RELEASED)}"
    fi
  done
  [ -z "$UNCLOSED" ] || stopped "the ruling did not close $UNCLOSED; the conversation is not closed, so a re-run resolves it"
  # The ruling is the answer those gates now carry, recorded in the sitting's
  # own words among the visit's actions.
  record_action "Ruled: $(printf '%s' "$ANSWER" | sed 's/^ruled: *//')"
  if [ -n "$ANSWERING" ]; then
    [ -z "$ACCEPT" ] || take_recommendation
    echo "ANSWERED $TO_ANSWER for conversation $CONVERSATION on $SUBJECT; the conversation stays open, and its sign-off reads each of those gates as already cleared"
    tell_approval
    exit 0
  fi

  # 4. The recommendation.
  [ -z "$ACCEPT" ] || take_recommendation

  if [ -n "$STAY" ]; then
    # 5. Stay for the return. The conversation waits on its gate: the open one
    # read before the first write, or the one filed now on the piece this call
    # sent, through gctk gate create, which also writes the conversation's
    # edge onto it. It is filed only here, once every other
    # write of the call has landed, because its stall check reads the waits
    # the call wrote: the rework's ask and what that waits on, and the
    # headline's edges. A piece that has closed by now needs no gate, and the
    # line names the piece itself, which the entry reads as back. A refused or
    # failed gate stops the call with every other write landed, and the same
    # call, run again once what stopped it is settled, files it.
    # The `staying:` line that names what the conversation waits on comes
    # next, so the sitting's entry finds it and tells a stay that stopped
    # before it from one whose work is out or has returned.
    # The guarded write last drops the claim and its lease and keeps the
    # assignee, so the sitting idle-sleeps once no tab is attached, and the
    # close of what the conversation waits on makes it the sitting's ready
    # work, which wakes it. On a conversation that already reads open, as on a
    # re-run or a second stay from a sitting woken early, the write changes
    # nothing, and its guard is what finds a dismiss that closed the
    # conversation while this call ran.
    if [ -n "$STAY_KEPT" ]; then
      STAY_ON="$STAY_KEPT"
    else
      PROW=$(show_row "$STAY_PIECE") \
        || stopped "$STAY_PIECE, the work this stay comes back for, could not be read to tell whether it has closed, which decides whether it needs a gate; every gate above is answered, the conversation is not yet left to wait, and a re-run files its gate"
      if [ "$(printf '%s' "$PROW" | jq -r '(.status // "") | ascii_downcase')" = closed ]; then
        STAY_ON="$STAY_PIECE"
        echo "$STAY_PIECE, the work this stay comes back for, has closed already, so it needs no gate: the stay names it, and the entry reads it as back"
      else
        GATE_RC=0
        GATE_ID=$("$GCTK" gate create --type "$STAY_GATE_TYPE" --await-id "$STAY_PIECE" --blocks "$CONVERSATION" </dev/null) || GATE_RC=$?
        case "$GATE_RC" in
          0) ;;
          2) stopped "gctk gate create refused the stay's gate on $STAY_PIECE, and its message above says why. Every gate above is answered and what this ruling sends is sent, but the conversation is not yet left to wait; once what that message names is settled, the same call files the gate and stays" ;;
          *) stopped "the stay's gate on $STAY_PIECE was not filed (gctk gate create exited $GATE_RC), and its message above says which read or write did not land; every gate above is answered, the conversation is not yet left to wait, and a re-run files it" ;;
        esac
        GATE_ID=$(printf '%s\n' "$GATE_ID" | tail -n 1 | tr -d '[:space:]')
        case "$GATE_ID" in
          "${CONVERSATION%%-*}"-?*) STAY_ON="$GATE_ID" ;;
          *) stopped "gctk gate create exited 0 and named no gate in conversation $CONVERSATION's store ('$GATE_ID'), so the line that names the stay's gate cannot be written; every gate above is answered, the conversation is not yet left to wait, and a re-run finds the gate the verb filed" ;;
        esac
      fi
    fi
    STAY_LINE="staying: $STAY (waits on $(printf '%s' "$STAY_ON" | sed 's/ /, /g'))"
    gc bd update "$CONVERSATION" --append-notes "$STAY_LINE" >/dev/null 2>&1 \
      || stopped "the store refused the staying: line that names what conversation $CONVERSATION waits on, which the sitting's entry reads to tell a stay that stopped short from one whose work is out; every gate above is answered, the conversation is not yet left to wait, and a re-run writes it"
    STAY_RC=0
    gc bd update "$CONVERSATION" --if-assignee "$HOLDER" --if-status "$CONV_STATUS" --status open >/dev/null 2>&1 || STAY_RC=$?
    case "$STAY_RC" in
      0) ;;
      13)
        BACK=$(show_row "$CONVERSATION") || BACK=""
        case "$(printf '%s' "$BACK" | jq -r '"\(.assignee // "")/\((.status // "") | ascii_downcase)"' 2>/dev/null)" in
          "$HOLDER/open") ;;
          */closed) stopped "conversation $CONVERSATION was closed while this call ran, by a dismiss or another sign-off, so nothing stays" ;;
          *) stopped "conversation $CONVERSATION moved while this call ran, so it was not left waiting for its sitting's return; re-run to stay from where it is now" ;;
        esac ;;
      *) stopped "the store refused the write that leaves conversation $CONVERSATION waiting under $HOLDER (gc bd update exited $STAY_RC); its staying: line and what it names are written, and a re-run makes the write" ;;
    esac
    # What the conversation waits on can close before it waits on it, as on a
    # re-run once the work has landed, and then that close neither wakes the
    # sitting nor sends it Gas City's notice that a blocker closed. Gas City
    # keeps a sitting that is up awake for a ready conversation, and gives it no
    # turn for it (gascity 6589a7df4, cmd/gc/compute_awake_set.go: the idle
    # sleep spares assigned work). So the sitting runs its entry now.
    record_action "Kept this conversation open, to come back once the work it stays for is ready for your review or has closed, and compare it then with what was agreed."
    for w in $STAY_UNRETURNED; do
      echo "$w, which this ruling sends, brings no return of its own: the stay comes back for $STAY_FOR alone. Say so in the hand-back"
    done
    if [ "$STAY_ON" = "$STAY_FOR" ]; then
      echo "STAYING conversation $CONVERSATION on $SUBJECT under $HOLDER: it comes back for $STAY_FOR, which has closed. Run the entry now: it reads that work as returned, which the sitting then carries out at once"
    else
      echo "STAYING conversation $CONVERSATION on $SUBJECT under $HOLDER: it waits on the gate $STAY_ON, which the landing order resolves once $STAY_FOR's PR reads needs-review or merging in its own right, or once $STAY_FOR closes. Run the entry now: it reads waiting while that gate is open, and returned once it has closed, which the sitting then carries out at once"
    fi
    tell_approval
    exit 0
  fi

  # 5. Close the conversation. The work-record gate the close runs wants
  # gc.work_outcome, stamped in a write of its own so it never decides whether
  # the conversation closes. The sitting holds the conversation, so a plain
  # close is the holder's own; --force covers an actor bd does not read as its
  # holder. The PR comment drawn after it cannot be taken back, so a close the
  # store refuses both ways stops the sign-off.
  if [ "$CONV_STATUS" != closed ]; then
    work_outcome_noop "$CONVERSATION" gc bd
    gc bd close "$CONVERSATION" --reason "$OUTCOME" >/dev/null 2>&1 \
      || gc bd close "$CONVERSATION" --reason "$OUTCOME" --force >/dev/null 2>&1 \
      || stopped "the store refused the close of conversation $CONVERSATION; every gate above is answered, and a re-run closes it"
  fi
  SIGNED=closed
else
  # Cut short: the gates stay open and owed, with their replies in place, and
  # the conversation goes back to the operator's queue with one write guarded
  # on the sitting that holds it and on the status read above, which drops the
  # claim's lease. A conversation already in the queue has no sitting to hand
  # it back from. One that reads closed has ended, by a dismiss or an earlier
  # sign-off, and bd's close keeps its assignee, so a write guarded on the
  # holder alone would reopen it: it stays closed. A dismiss that lands between
  # the read and the write fails the status guard (exit 13), and a read then
  # finds the conversation closed. A guard that misses because another writer
  # already put the conversation back in the queue leaves it where this
  # hand-back puts it.
  BACK_AT=""
  if [ "$CONV_STATUS" = closed ]; then
    echo "conversation $CONVERSATION already reads closed, so it stays closed and is not handed back"
  elif [ "$HOLDER" = human ]; then
    BACK_AT="human/open"
  else
    BACK_RC=0
    gc bd update "$CONVERSATION" --if-assignee "$HOLDER" --if-status "$CONV_STATUS" --assignee human --status open >/dev/null 2>&1 || BACK_RC=$?
    case "$BACK_RC" in
      0) BACK_AT="human/open" ;;
      13)
        BACK=$(show_row "$CONVERSATION") || BACK=""
        BACK_AT=$(printf '%s' "$BACK" | jq -r '"\(.assignee // "")/\((.status // "") | ascii_downcase)"' 2>/dev/null)
        case "$BACK_AT" in
          human/open) ;;
          */closed) echo "conversation $CONVERSATION was closed while this sign-off ran, so it stays closed and is not handed back" ;;
          *) stopped "conversation $CONVERSATION moved while this sign-off ran (it reads ${BACK_AT:-unreadable}), so its hand-back from $HOLDER was not written; re-run to hand it back from where it is now" ;;
        esac ;;
      *) stopped "the store refused the hand-back of conversation $CONVERSATION from $HOLDER to the operator's queue (gc bd update exited $BACK_RC); re-run once the store answers" ;;
    esac
  fi
  SIGNED="already closed"
  [ "$BACK_AT" != human/open ] || SIGNED="back in the operator's queue"
fi

# 6. The comment that shows the visit on the subject's PR, drawn again from
# the conversation now that it reads closed, so it shows the conclusion and the
# actions. Best effort and update-only: a conversation whose sitting named no
# topic has no comment, and the hand-back recorded after this sign-off draws it
# again with the closing words. A cut-short conversation is open, and its
# comment shows nothing the hand-back changed.
if [ "$SIGNED" = closed ]; then
  REMINDER=$(pack_script pr-sitting-comment.sh) && { "$REMINDER" refresh --sitting "$CONVERSATION" || true; }
fi
echo "SIGNED OFF conversation $CONVERSATION on $SUBJECT ($SIGNED)"
tell_approval
