#!/usr/bin/env bash
# Hermetic test for the gc-helm `open` verb: it files a conversation about a
# bead in the operator's queue.
#
# A conversation is an ordinary task that tracks the one bead it is about,
# assigned to `human` while it waits in the operator's queue
# (assets/scripts/conversation.sh). `gc-helm open <bead-id>` resolves the bead
# (`gc bd show`) BEFORE it files anything, and exits 4 ("verb runtime failure",
# the documented bead-not-found code) with nothing filed when the id does not
# resolve: a conversation on an unresolvable id would wait in the queue with
# nothing to be about. The gate fails CLOSED on every unhappy reading, because
# the only alternative is a conversation on an unverified bead.
#
# This test runs the REAL gc-helm.sh (invoked via `sh`, as shipped) with a
# stubbed `gc` on PATH — no live city, Dolt, network, or sessions. Covered:
#   (EXISTS)   a resolvable bead gets a conversation: one create, a task that
#              tracks the bead and is assigned to `human`, exit 0
#   (QUEUED)   a conversation already waiting in the queue is joined, exit 0,
#              nothing created; a new reason is appended to its notes in a
#              write guarded on its waiting there, and a concern it already
#              carries is not appended again
#   (JOIN-*)   a join is reported only once the conversation, read after the
#              join's guarded append, still waits in the queue: one a dismiss
#              closed or a sitting took, before the write or after it, is
#              passed over and the concern filed fresh; a failed append, an
#              unread row, or a listing that does not answer again exits 4
#   (HELD)     a conversation a sitting holds is not joined: a fresh one is
#              filed in the queue
#   (TWO-TRACKS) a task assigned to human that tracks the bead and another is
#              no conversation: open joins a real one beside it, or files its
#              own, and never writes to it
#   (UNREAD)   a candidate whose own row does not read files nothing, exit 4
#   (OPEN-JSON) --json prints {subject, conversation, filed}
#   (ALLOWDUP) --allow-duplicate files a fresh conversation beside a queued one
#   (REPLY-PART) a conversation filed whose reply onto the gate the store
#              refuses exits 4, and --json still names the conversation
#   (REPLY-EARLY) --json names the conversation before its reply onto the
#              gate is written, and answers it once
#   (ALLOWDUP-AGAIN) --allow-duplicate on a concern a queued conversation holds
#              as its ask lands on it, completes its reply, and files nothing
#   (CONVERSATION) --conversation completes the conversation it names, which a
#              sitting has taken out of the queue, files nothing, and says the
#              sitting has it; one that holds another ask or is closed files
#              nothing, exit 4, and beside --new-subject it is refused, exit 2
#   (IF-SUBJECT) --if-subject files only while the reference names that subject:
#              a successor, a PR's anchor or a gate's waiter that is another
#              bead files nothing, exit 4, and beside --new-subject it is
#              refused, exit 2
#   (GATE)     a human gate names the one bead still waiting on it, and the
#              conversation replies to the gate; none waiting files nothing and
#              says why
#   (GATE-TWO) a gate two open beads wait on files about the one whose wait on
#              it is oldest, its ask what is asked, a question's included, and
#              a note on the create naming the other bead, as a concern leaves
#              one on a conversation it joins, while a join onto a conversation
#              whose note already names it notes nothing; a caller that showed
#              the other bead, or a read of the waits that answers without a
#              bead, files nothing, exit 4
#   (GATE-TWO-SAME-ASK) a conversation that asks the question already and names
#              no other bead, joined through the gate, takes the note naming
#              the other bead and no copy of the question
#   (RETRY-WAITERS) a save again finds the conversation a failed save filed by
#              its question, with --conversation and with no id, after the beads
#              waiting on the gate change, and notes the ones it holds now;
#              another question is refused, exit 4
#   (FROM)     --from names the bead the gate was reached from: a gate several
#              open beads wait on files about that one, with a note naming the
#              other; one that holds it only through another bead is taken as
#              without --from; one that no longer holds it, or whose holds do
#              not read, files nothing, exit 4; beside --new-subject it is
#              refused, exit 2
#   (MISSING)  bd show's `{"error": …}` OBJECT answer -> exit 4, NOTHING filed
#   (MISMATCH) bd show answering a DIFFERENT bead -> exit 4, nothing filed
#   (NORIG)    an id prefix matching no rig -> exit 4 naming the prefix
#   (NOCONVERSE) a city-store bead, whose rig carries no converse template,
#              files nothing and joins no conversation waiting on it, exit 4,
#              saying where the question goes instead; a city-store gate about
#              one is refused the same way, in the first line open prints
#   (DOWN)     an empty answer (wedged data plane) -> exit 4, message says
#              "could not verify", NOT "bead not found" — different operator move
#   (CTRLCHR)  control chars in the payload (invalid --json) never read as
#              "missing" when the bead is really there
#   (ORDER)    static: the existence gate precedes the create in the source
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SCRIPT="$HERE/gc-helm.sh"
TMP="$(mktemp -d "${TMPDIR:-/tmp}/gctk-gc-helm-open-test.XXXXXX")"
trap 'rm -rf "$TMP"' EXIT

PASS=0; FAIL=0
ok()  { PASS=$((PASS + 1)); echo "ok   - $1"; }
bad() { FAIL=$((FAIL + 1)); echo "FAIL - $1"; }
eq()  { [ "$1" = "$2" ] && ok "$3" || bad "$3 (got '$1' want '$2')"; }

[ -f "$SCRIPT" ] && ok "gc-helm.sh present" || bad "gc-helm.sh missing at $SCRIPT"

mkdir -p "$TMP/bin"

# --- gc stub ------------------------------------------------------------------
# One rig (prefix tk), which carries converse, and the city store (prefix hq),
# which carries none. `bd show` answers from $FAKE_SHOW_MODE so each case can
# pick the exact payload shape the real `bd show` emits for that reading; the
# gate ids tk-gate* and hq-gate* read as human gates. Every MUTATING call
# (create, update, close, dep add) is appended to $FAKE_CALLS so "nothing was
# filed" is asserted against the actual argv, not against exit status alone;
# reads are not.
#   bd dep list <bead> --direction=up --type tracks — the tasks that track the
#     bead: one row for $FAKE_CONV when set, with assignee $FAKE_CONV_ASSIGNEE
#     (default human) and status $FAKE_CONV_STATUS (default open), and one for
#     $FAKE_TWO when set, an older task assigned to human. The bead is recorded,
#     so the tasks' own rows can name it.
#   bd show $FAKE_CONV — that conversation's own row as the store reads it
#     now: its ask $FAKE_CONV_DESC (default "an earlier concern"), its notes
#     $FAKE_CONV_NOTES (default none) followed by each note an update appended,
#     and the status and assignee it has now. Those are $FAKE_CONV_NOW_STATUS
#     and $FAKE_CONV_NOW_ASSIGNEE, which default to the listing's, so a case
#     can move the conversation out of the queue after open's listing. Once an
#     update closes it ($FAKE_CLOSE_ON_APPEND), it reads closed.
#     $FAKE_CONV_UNREADABLE makes the row fail to read.
#   bd update $FAKE_CONV — checks --if-assignee and --if-status against the
#     status and assignee the conversation has now, exiting 13 with nothing
#     written on a mismatch, as bd's guard does, then appends its note.
#     $FAKE_GUARD_MISS makes the guard miss whatever it reads, as a writer
#     landing between open's read and its write does; $FAKE_APPEND_FAIL fails
#     the write (exit 1); and $FAKE_CLOSE_ON_APPEND closes the conversation
#     just after the append, as a dismiss landing before open reads it again
#     does.
#   bd dep list ... --type tracks fails from the $FAKE_TRACKS_FAIL_FROM-th
#     listing on, when set.
#   bd dep list <gate> --direction=up --type blocks — the beads waiting on the
#     gate: $FAKE_WAITERS, a JSON array.
#   bd list --id <ids> — each named bead's own row, with its edges, for the
#     comma-separated ids. $FAKE_CONV tracks the recorded bead alone, its
#     ask $FAKE_CONV_DESC and its replies-to edges the ones `dep add` recorded, and
#     $FAKE_TWO tracks it and tk-elsewhere, so it is no conversation. Any other
#     id is the conversation a create filed: a task that tracks the subject its
#     --deps named and carries the assignee it was filed with. Its replies-to
#     edges are the ones `dep add` recorded. Under $FAKE_REPLY_REFUSED a
#     `dep add` exits 1 and records nothing, as a store that refused the edge.
#     Under $FAKE_REPLY_SEES, a file, `dep add` copies it to
#     $FAKE_REPLY_SEES.at-reply first, so a case that sends open's stdout there
#     reads what open had answered when its reply was written.
#     An id in $FAKE_LIST_DROPS is left out, as a row the store did not return,
#     and an id $FAKE_WAITER_ROWS (a JSON object) keys answers that row, as a
#     bead waiting on a gate, its blocks edge carrying when the wait began.
#   bd create — files tk-conv1, keeping its ask (-d) in $TMP_CREATE_DESC and
#     its note (--notes) in $TMP_CREATE_NOTES, so a case reads each whole.
{ printf '#!%s\n' "${BASH:-/usr/bin/env bash}"; cat; } > "$TMP/bin/gc" <<'GC'
case "$1 ${2:-}" in
  "rig list")
    # This stub's opens are all bead ids, which pass through the resolver with no
    # PR search; the existence gate and conversation lookups run unscoped (the
    # stub ignores --db), so the path needs no .beads dir and only the prefix
    # mapping matters here. The HQ row, the city store, leads, as gc lists it.
    jq -n '{rigs:[{name:"mycity", path:"/nonexistent-city", prefix:"hq", hq:true},
                  {name:"gc-toolkit", path:"/nonexistent-rig", prefix:"tk", hq:false}]}' ;;
  "agent list")
    # The import-resolved roster rig_carries_converse reads, in the shape
    # `gc agent list --json` gives it: gc-toolkit registers a converse sitting
    # template, and the city's own agents carry no dir, so the city store
    # carries none.
    jq -n '{agents:[{qualified_name:"gc-toolkit.mayor", name:"mayor", scope:"city"},
                    {qualified_name:"gc-toolkit/gc-toolkit.converse-claude-opus", name:"converse-claude-opus", dir:"gc-toolkit", scope:"rig"}]}' ;;
  "bd show")
    if [ -n "${FAKE_CONV:-}" ] && [ "$3" = "$FAKE_CONV" ]; then
      [ -z "${FAKE_CONV_UNREADABLE:-}" ] || exit 1
      _notes="${FAKE_CONV_NOTES:-}"
      if [ -s "$TMP_NOTES" ]; then _notes="${_notes:+$_notes
}$(cat "$TMP_NOTES")"; fi
      _now_st=$(cat "$TMP_NOW_STATUS" 2>/dev/null || printf '%s' "${FAKE_CONV_NOW_STATUS:-${FAKE_CONV_STATUS:-open}}")
      jq -n --arg i "$3" --arg d "${FAKE_CONV_DESC:-an earlier concern}" --arg n "$_notes" \
            --arg st "$_now_st" --arg a "${FAKE_CONV_NOW_ASSIGNEE:-${FAKE_CONV_ASSIGNEE:-human}}" \
        '[{id:$i, title:"an earlier concern", description:$d, notes:$n, status:$st, issue_type:"task", assignee:$a}]'
      exit 0
    fi
    case "$3" in
      tk-gate*|hq-gate*)
        jq -n --arg i "$3" '[{id:$i, title:"Approve the rollout", description:"Gate on the waiting bead. Approve it or say why not.", status:"open", issue_type:"gate", await_type:"human", await_id:"rollout"}]'
        exit 0 ;;
    esac
    case "$FAKE_SHOW_MODE" in
      found)     jq -n --arg i "$3" '[{id:$i, title:"a real bead", status:"open"}]' ;;
      # The REAL not-found answer: a bare object, not an array, exit 1.
      missing)   printf '{\n  "error": "no issues found matching the provided IDs",\n  "schema_version": 1\n}\n'; exit 1 ;;
      # Resolves, but to some OTHER bead than the one typed.
      mismatch)  jq -n '[{id:"tk-somethingelse", title:"a different bead"}]' ;;
      # Wedged data plane: nothing at all on stdout.
      down)      exit 1 ;;
      # Wedged data plane that DOES answer — same error channel as not-found,
      # different error. Existence is unknown, not disproved.
      dberror)   printf '{"error":"dial tcp 127.0.0.1:3307: connect: connection refused","schema_version":1}\n'; exit 1 ;;
      # A real bead whose notes carry raw control chars (invalid --json).
      ctrlchr)   printf '[{"id":"%s","title":"ctl\002chars","notes":"a\001b"}]\n' "$3" ;;
      # A settled item on the DONE band: it exists, it just closed. No successor,
      # so the resolver passes it through and the closed-subject gate must catch it.
      closed)    jq -n --arg i "$3" '[{id:$i, title:"a settled bead", status:"closed"}]' ;;
    esac ;;
  "bd dep")
    case "${3:-}" in
      list)
        case " $* " in
          *" --type tracks "*)
            _tn=$(( $(cat "$TMP_TRACKS_READS" 2>/dev/null || echo 0) + 1 )); printf '%s' "$_tn" > "$TMP_TRACKS_READS"
            if [ -n "${FAKE_TRACKS_FAIL_FROM:-}" ] && [ "$_tn" -ge "$FAKE_TRACKS_FAIL_FROM" ]; then
              echo "bd dep list: data plane down" >&2; exit 1
            fi
            printf '%s' "$4" > "$TMP_TRACKED"
            _rows='[]'
            if [ -n "${FAKE_TWO:-}" ]; then
              _rows=$(jq -c --arg c "$FAKE_TWO" '. + [{id:$c, issue_type:"task", status:"open", assignee:"human", title:"a task about two beads", created_at:"2026-09-01T00:00:00Z", dependency_type:"tracks"}]' <<< "$_rows")
            fi
            if [ -n "${FAKE_CONV:-}" ]; then
              _rows=$(jq -c --arg c "$FAKE_CONV" --arg a "${FAKE_CONV_ASSIGNEE:-human}" --arg st "${FAKE_CONV_STATUS:-open}" \
                '. + [{id:$c, issue_type:"task", status:$st, assignee:$a, title:"an earlier concern", created_at:"2026-10-01T00:00:00Z", dependency_type:"tracks"}]' <<< "$_rows")
            fi
            printf '%s\n' "$_rows" ;;
          *" --type blocks "*) printf '%s\n' "${FAKE_WAITERS:-[]}" ;;
          *) printf '[]\n' ;;
        esac ;;
      *)
        printf 'bd dep %s\n' "$*" >> "$FAKE_CALLS"
        if [ "${3:-}" = add ] && [ -n "${FAKE_REPLY_SEES:-}" ]; then
          cat "$FAKE_REPLY_SEES" > "$FAKE_REPLY_SEES.at-reply"
        fi
        if [ "${3:-}" = add ] && [ -n "${FAKE_REPLY_REFUSED:-}" ]; then
          echo "bd dep add: the store refused the edge" >&2; exit 1
        fi
        [ "${3:-}" = add ] && printf '%s %s\n' "$4" "$5" >> "$TMP_REPLIES"
        : ;;
    esac ;;
  "bd list")
    # Each named bead's own row (--id, comma-separated).
    _ids=""; _prev=""
    for a in "$@"; do [ "$_prev" = "--id" ] && _ids="$a"; _prev="$a"; done
    _out='[]'
    _tracked="$(cat "$TMP_TRACKED" 2>/dev/null || true)"
    for _id in $(printf '%s' "$_ids" | tr ',' ' '); do
      case ",${FAKE_LIST_DROPS:-}," in *",$_id,"*) continue ;; esac
      if [ -n "${FAKE_WAITER_ROWS:-}" ] && _row=$(jq -ce --arg i "$_id" '.[$i] // empty' <<< "$FAKE_WAITER_ROWS"); then
        :
      elif [ -n "${FAKE_CONV:-}" ] && [ "$_id" = "$FAKE_CONV" ]; then
        _reps="$(awk -v c="$_id" '$1 == c {print $2}' "$TMP_REPLIES" 2>/dev/null | jq -Rsc --arg c "$_id" '[ split("\n")[] | select(. != "") | {issue_id:$c, depends_on_id:., type:"replies-to"} ]')"
        _row=$(jq -n --arg c "$_id" --arg a "${FAKE_CONV_ASSIGNEE:-human}" --arg st "${FAKE_CONV_STATUS:-open}" --arg s "$_tracked" \
            --arg d "${FAKE_CONV_DESC:-an earlier concern}" --argjson r "${_reps:-[]}" \
          '{id:$c, issue_type:"task", status:$st, assignee:$a, title:"an earlier concern", description:$d, created_at:"2026-10-01T00:00:00Z",
            dependencies:([{issue_id:$c, depends_on_id:$s, type:"tracks"}] + $r)}')
      elif [ -n "${FAKE_TWO:-}" ] && [ "$_id" = "$FAKE_TWO" ]; then
        _row=$(jq -n --arg c "$_id" --arg s "$_tracked" \
          '{id:$c, issue_type:"task", status:"open", assignee:"human", title:"a task about two beads", created_at:"2026-09-01T00:00:00Z",
            dependencies:[{issue_id:$c, depends_on_id:$s, type:"tracks"}, {issue_id:$c, depends_on_id:"tk-elsewhere", type:"tracks"}]}')
      else
        _subj="$(cat "$TMP_SUBJ" 2>/dev/null || true)"
        _asg="$(cat "$TMP_ASG" 2>/dev/null || true)"
        _reps="$(awk -v c="$_id" '$1 == c {print $2}' "$TMP_REPLIES" 2>/dev/null | jq -Rsc --arg c "$_id" '[ split("\n")[] | select(. != "") | {issue_id:$c, depends_on_id:., type:"replies-to"} ]')"
        _row=$(jq -n --arg c "$_id" --arg s "$_subj" --arg a "$_asg" --argjson r "${_reps:-[]}" \
          '{id:$c, issue_type:"task", status:"open", assignee:$a,
            dependencies:((if $s == "" then [] else [{issue_id:$c, depends_on_id:$s, type:"tracks"}] end) + $r)}')
      fi
      _out=$(jq -c --argjson r "$_row" '. + [$r]' <<< "$_out")
    done
    printf '%s\n' "$_out" ;;
  "bd create")
    printf 'bd create %s\n' "$*" >> "$FAKE_CALLS"
    # FAKE_CREATE_ERROR models bd REJECTING the create (e.g. a title over the
    # cap): the real bd answers a bare {"error":…} OBJECT on stdout, exit 1.
    if [ -n "${FAKE_CREATE_ERROR:-}" ]; then
      printf '{"error":"%s","schema_version":1}\n' "$FAKE_CREATE_ERROR"; exit 1
    fi
    _prev=""
    for a in "$@"; do
      case "$_prev" in
        --deps) printf '%s' "${a#tracks:}" > "$TMP_SUBJ" ;;
        --assignee) printf '%s' "$a" > "$TMP_ASG" ;;
        -d) printf '%s' "$a" > "$TMP_CREATE_DESC" ;;
        --notes) printf '%s' "$a" > "$TMP_CREATE_NOTES" ;;
      esac
      _prev="$a"
    done
    jq -n '{id:"tk-conv1"}' ;;
  "bd update")
    printf '%s\n' "bd update ${*:3}" >> "$FAKE_CALLS"
    if [ -n "${FAKE_CONV:-}" ] && [ "$3" = "$FAKE_CONV" ]; then
      _id="$3"; shift 3
      _ifa_set=0; _ifa=""; _ifs_set=0; _ifs=""; _note_set=0; _note=""
      while [ $# -gt 0 ]; do
        case "$1" in
          --if-assignee)  _ifa_set=1; _ifa="${2-}"; shift 2 ;;
          --if-status)    _ifs_set=1; _ifs="${2-}"; shift 2 ;;
          --append-notes) _note_set=1; _note="${2-}"; shift 2 ;;
          *) shift ;;
        esac
      done
      [ -z "${FAKE_APPEND_FAIL:-}" ] || exit 1
      _now_st=$(cat "$TMP_NOW_STATUS" 2>/dev/null || printf '%s' "${FAKE_CONV_NOW_STATUS:-${FAKE_CONV_STATUS:-open}}")
      _now_as="${FAKE_CONV_NOW_ASSIGNEE:-${FAKE_CONV_ASSIGNEE:-human}}"
      if [ "$_ifa_set$_ifs_set" != 00 ] && [ -n "${FAKE_GUARD_MISS:-}" ]; then exit 13; fi
      if [ "$_ifa_set" = 1 ] && [ "$_now_as" != "$_ifa" ]; then exit 13; fi
      if [ "$_ifs_set" = 1 ] && [ "$_now_st" != "$_ifs" ]; then exit 13; fi
      if [ "$_note_set" = 1 ]; then printf '%s\n' "$_note" >> "$TMP_NOTES"; fi
      [ -z "${FAKE_CLOSE_ON_APPEND:-}" ] || printf 'closed' > "$TMP_NOW_STATUS"
    fi ;;
  "bd close")
    printf '%s\n' "bd close ${*:3}" >> "$FAKE_CALLS" ;;
esac
exit 0
GC
chmod +x "$TMP/bin/gc"

export PATH="$TMP/bin:$PATH"
export FAKE_CALLS="$TMP/calls" TMP_SUBJ="$TMP/subj" TMP_ASG="$TMP/asg" TMP_REPLIES="$TMP/replies" TMP_TRACKED="$TMP/tracked"
export TMP_NOTES="$TMP/notes" TMP_NOW_STATUS="$TMP/now-status" TMP_TRACKS_READS="$TMP/tracks-reads"
export TMP_CREATE_DESC="$TMP/create-desc" TMP_CREATE_NOTES="$TMP/create-notes"
# Neutralize any inherited helm fixture hook so enumerate_rigs uses the stub.
unset GC_HELM_FIXTURE || true
# Keep the cache out of the operator's real cache dir.
export TMPDIR="$TMP"

# reset_store — forget the conversation an earlier case filed, with the ask and
# the note its create carried, the notes an update appended, a close an update
# made, and the listings counted.
reset_store() {
    : > "$FAKE_CALLS"; rm -f "$TMP_SUBJ" "$TMP_ASG" "$TMP_TRACKED" "$TMP_NOTES" "$TMP_NOW_STATUS" "$TMP_TRACKS_READS"
    rm -f "$TMP_CREATE_DESC" "$TMP_CREATE_NOTES"
    : > "$TMP_REPLIES"
}

# run_open <show-mode> <bead-id> [args...] -> sets RC/OUT/ERR/CALLS
run_open() {
    reset_store
    export FAKE_SHOW_MODE="$1"; _ro_bead="$2"; shift 2
    set +e
    OUT="$(sh "$SCRIPT" open "$_ro_bead" "$@" 2>"$TMP/err")"; RC=$?
    set -e
    ERR="$(cat "$TMP/err")"
    CALLS="$(cat "$FAKE_CALLS")"
}

# --- (EXISTS) the happy path ---------------------------------------------------
# A positive control first: a gate that rejects everything would pass every
# fail-closed assertion below while breaking the verb outright.
unset FAKE_CONV FAKE_WAITERS || true
run_open found tk-real1
eq "$RC" "0" "(EXISTS) a resolvable bead exits 0"
CREATE=$(grep '^bd create' <<< "$CALLS" || true)
[ "$(grep -c '^bd create' <<< "$CALLS" || true)" = 1 ] \
  && ok "(EXISTS) one create files the conversation" || bad "(EXISTS) one create (calls: $CALLS)"
# The stub records `$*`, so quoting is flattened — match the argv words.
grep -q -- '-t task' <<< "$CREATE" \
  && ok "(EXISTS) the conversation is an ordinary task" || bad "(EXISTS) task type (calls: $CALLS)"
grep -q -- '--deps tracks:tk-real1' <<< "$CREATE" \
  && ok "(EXISTS) it tracks the bead, on the create" || bad "(EXISTS) tracks edge on the create (calls: $CALLS)"
grep -q -- '--assignee human' <<< "$CREATE" \
  && ok "(EXISTS) it waits in the operator's queue (assigned to human), on the create" \
  || bad "(EXISTS) assignee human on the create (calls: $CALLS)"
grep -qE 'task_kind|gc\.routed_to|gc\.continuation_group' <<< "$CALLS" \
  && bad "(EXISTS) a conversation carries no pack metadata (calls: $CALLS)" \
  || ok "(EXISTS) no pack metadata is stamped"
grep -q '^bd close' <<< "$CALLS" \
  && bad "(EXISTS) the conversation it filed must not be closed (calls: $CALLS)" \
  || ok "(EXISTS) the conversation it filed stays open"
grep -q 'conversation tk-conv1 filed on tk-real1' <<< "$OUT" \
  && ok "(EXISTS) success names the conversation and its bead" || bad "(EXISTS) success sentence (out: $OUT)"
grep -q "operator's queue" <<< "$OUT" \
  && ok "(EXISTS) …and says it waits in the operator's queue" || bad "(EXISTS) queue named (out: $OUT)"
grep -q 'engage tk-real1' <<< "$OUT" \
  && ok "(EXISTS) …and the engage action needed next" || bad "(EXISTS) success points at engage (out: $OUT)"

# --- (QUEUED) a conversation waiting in the queue is joined -------------------
export FAKE_CONV=tk-conv0
run_open found tk-real1
eq "$RC" "0" "(QUEUED) a bead whose conversation waits in the queue exits 0"
grep -q 'conversation tk-conv0 is already open' <<< "$OUT" \
  && ok "(QUEUED) prints the queued conversation's id" || bad "(QUEUED) existing conversation reported (out: $OUT)"
grep -q 'engage tk-real1' <<< "$OUT" \
  && ok "(QUEUED) points the operator at engage" || bad "(QUEUED) points at engage (out: $OUT)"
[ -z "$CALLS" ] \
  && ok "(QUEUED) with no new concern, nothing is written" || bad "(QUEUED) wrote something (calls: $CALLS)"
run_open found tk-real1 --reason "the cost question" --body "Compare the two options."
eq "$RC" "0" "(QUEUED) a concern that joins a queued conversation exits 0"
grep -q '^bd create' <<< "$CALLS" \
  && bad "(QUEUED) a second concern must join, not file (calls: $CALLS)" \
  || ok "(QUEUED) a second concern files no second conversation"
grep -q 'bd update tk-conv0 --if-assignee human --if-status open --append-notes Another concern joined this conversation: the cost question' <<< "$CALLS" \
  && ok "(QUEUED) the concern is appended to the queued conversation's notes, guarded on its waiting in the queue" \
  || bad "(QUEUED) the concern joins the conversation's notes under the queue guard (calls: $CALLS)"
grep -q 'Compare the two options' <<< "$CALLS" \
  && ok "(QUEUED) …with its body" || bad "(QUEUED) body appended (calls: $CALLS)"
grep -q 'conversation tk-conv0 is already open' <<< "$OUT" \
  && ok "(QUEUED) …and reported joined once it reads back" || bad "(QUEUED) join reported (out: $OUT err: $ERR)"
# The same concern again joins nothing. A caller that asks on every pass while
# its condition stands, as deferred dispatch's capped arm does, re-sends the
# words the conversation already carries, in a note an earlier join appended or
# as the ask it was filed with.
export FAKE_CONV_NOTES="Another concern joined this conversation: the cost question

Compare the two options."
run_open found tk-real1 --reason "the cost question" --body "Compare the two options."
eq "$RC" "0" "(QUEUED) the same concern again exits 0"
[ -z "$CALLS" ] \
  && ok "(QUEUED) a concern an earlier join appended is not appended again" \
  || bad "(QUEUED) the same concern was appended again (calls: $CALLS)"
unset FAKE_CONV_NOTES
export FAKE_CONV_DESC="Compare the two options."
run_open found tk-real1 --reason "the cost question" --body "Compare the two options."
[ -z "$CALLS" ] \
  && ok "(QUEUED) a concern that is the conversation's own ask is not appended" \
  || bad "(QUEUED) the conversation's own ask was appended (calls: $CALLS)"
unset FAKE_CONV_DESC

# --- (JOIN-*) a concern is reported joined only once it reads back in the queue -
# The listing open chose from can be stale by the time it joins: a sitting can
# take the conversation, or a dismiss close it, before the write. A conversation
# that is no longer waiting in the queue cannot receive the concern, so open
# passes it over and files the concern as a conversation of its own, and a write
# or read-back that fails fails the open, so the concern is never reported
# waiting while nothing records it.
FAKE_APPEND_FAIL=1 run_open found tk-real1 --reason "the cost question" --body "Compare the two options."
eq "$RC" "4" "(JOIN-FAIL) an append that fails exits 4"
grep -q 'could not append the new concern to conversation tk-conv0' <<< "$ERR" \
  && ok "(JOIN-FAIL) …saying the concern did not join" || bad "(JOIN-FAIL) names the failed append (err: $ERR)"
grep -q 'already open' <<< "$OUT" \
  && bad "(JOIN-FAIL) …and must not report the conversation waiting (out: $OUT)" \
  || ok "(JOIN-FAIL) …and reports no conversation waiting with it"
grep -q '^bd create' <<< "$CALLS" \
  && bad "(JOIN-FAIL) …and files nothing beside the failed write (calls: $CALLS)" \
  || ok "(JOIN-FAIL) …and files nothing beside the failed write"

FAKE_CONV_NOW_STATUS=closed run_open found tk-real1 --reason "the cost question" --body "Compare the two options."
eq "$RC" "0" "(JOIN-CLOSED) a queued conversation a dismiss closed after open's listing exits 0"
grep -q 'bd update tk-conv0' <<< "$CALLS" \
  && bad "(JOIN-CLOSED) …and writes nothing onto the closed conversation (calls: $CALLS)" \
  || ok "(JOIN-CLOSED) …writes nothing onto the closed conversation"
grep -q 'bd create .*--title the cost question' <<< "$CALLS" \
  && ok "(JOIN-CLOSED) …and files the concern as a conversation of its own" \
  || bad "(JOIN-CLOSED) the concern is filed fresh (calls: $CALLS)"
grep -q 'conversation tk-conv1 filed on tk-real1' <<< "$OUT" \
  && ok "(JOIN-CLOSED) …reporting the conversation it filed" || bad "(JOIN-CLOSED) reports the fresh conversation (out: $OUT)"

FAKE_CONV_NOW_STATUS=in_progress FAKE_CONV_NOW_ASSIGNEE=gc-toolkit/gc-toolkit.tk-conv0 \
  run_open found tk-real1 --reason "the cost question"
eq "$RC" "0" "(JOIN-TAKEN) a queued conversation a sitting took after open's listing exits 0"
grep -q 'bd update tk-conv0' <<< "$CALLS" \
  && bad "(JOIN-TAKEN) …and writes nothing onto the sitting's conversation (calls: $CALLS)" \
  || ok "(JOIN-TAKEN) …writes nothing onto the sitting's conversation"
grep -q 'conversation tk-conv1 filed on tk-real1' <<< "$OUT" \
  && ok "(JOIN-TAKEN) …and files the concern in the queue" || bad "(JOIN-TAKEN) files fresh (out: $OUT calls: $CALLS)"

FAKE_GUARD_MISS=1 run_open found tk-real1 --reason "the cost question"
eq "$RC" "0" "(JOIN-GUARD) a conversation that leaves the queue between open's read and its write exits 0"
[ "$(grep -c '^bd update tk-conv0' <<< "$CALLS" || true)" = 1 ] \
  && grep -q '^bd update tk-conv0 --if-assignee human --if-status open --append-notes' <<< "$CALLS" \
  && ok "(JOIN-GUARD) …its one write is the guarded append, which the guard refuses" \
  || bad "(JOIN-GUARD) one guarded append (calls: $CALLS)"
grep -q 'conversation tk-conv1 filed on tk-real1' <<< "$OUT" \
  && ok "(JOIN-GUARD) …and the concern is filed in the queue instead" || bad "(JOIN-GUARD) files fresh (out: $OUT calls: $CALLS)"

FAKE_CLOSE_ON_APPEND=1 run_open found tk-real1 --reason "the cost question"
eq "$RC" "0" "(JOIN-CLOSED-AFTER) a conversation a dismiss closes after the append exits 0"
grep -q 'conversation tk-conv1 filed on tk-real1' <<< "$OUT" \
  && ok "(JOIN-CLOSED-AFTER) …and its read after the join sends the concern to a conversation of its own" \
  || bad "(JOIN-CLOSED-AFTER) files fresh once the read after the join reads closed (out: $OUT calls: $CALLS)"
grep -q 'already open' <<< "$OUT" \
  && bad "(JOIN-CLOSED-AFTER) …never reporting the closed one waiting (out: $OUT)" \
  || ok "(JOIN-CLOSED-AFTER) …never reporting the closed one waiting"

FAKE_CONV_UNREADABLE=1 run_open found tk-real1 --reason "the cost question"
eq "$RC" "4" "(JOIN-UNREAD) a conversation that does not read after the join exits 4"
grep -q '^bd update tk-conv0 --if-assignee human --if-status open --append-notes' <<< "$CALLS" \
  && ok "(JOIN-UNREAD) …after the guarded append, which an unread row cannot rule out" \
  || bad "(JOIN-UNREAD) the append is guarded (calls: $CALLS)"
grep -q 'could not be read after open joined it' <<< "$ERR" \
  && ok "(JOIN-UNREAD) …saying it could not be read" || bad "(JOIN-UNREAD) names the read (err: $ERR)"

FAKE_CONV_NOW_STATUS=closed run_open found tk-real1
eq "$RC" "0" "(JOIN-BARE) open with no concern beside a conversation closed after the listing exits 0"
grep -q 'conversation tk-conv1 filed on tk-real1' <<< "$OUT" \
  && ok "(JOIN-BARE) …and files a conversation in the queue rather than report the closed one" \
  || bad "(JOIN-BARE) files fresh (out: $OUT calls: $CALLS)"

FAKE_CONV_NOW_STATUS=closed FAKE_TRACKS_FAIL_FROM=2 run_open found tk-real1 --reason "the cost question"
eq "$RC" "4" "(JOIN-REREAD) a listing that does not answer after a conversation left the queue exits 4"
grep -q 'could not be read again' <<< "$ERR" \
  && ok "(JOIN-REREAD) …naming the read" || bad "(JOIN-REREAD) names the re-read (err: $ERR)"
grep -q '^bd create' <<< "$CALLS" \
  && bad "(JOIN-REREAD) …and files nothing it could not check (calls: $CALLS)" \
  || ok "(JOIN-REREAD) …and files nothing"

# --- (HELD) a conversation a sitting holds is not joined ----------------------
# A conversation held by a sitting is in that sitting, not in the queue, so a
# concern opened from the board waits in the queue as its own conversation.
export FAKE_CONV=tk-conv0 FAKE_CONV_ASSIGNEE=gc-toolkit/gc-toolkit.tk-conv0 FAKE_CONV_STATUS=in_progress
run_open found tk-real1
eq "$RC" "0" "(HELD) a bead whose conversation a sitting holds exits 0"
grep -q 'conversation tk-conv1 filed on tk-real1' <<< "$OUT" \
  && ok "(HELD) a fresh conversation is filed in the queue" || bad "(HELD) fresh conversation (out: $OUT calls: $CALLS)"
unset FAKE_CONV FAKE_CONV_ASSIGNEE FAKE_CONV_STATUS

# --- (TWO-TRACKS) a task that tracks two beads is no conversation -------------
# A task assigned to human that tracks the bead and another bead is ordinary
# work: a conversation tracks exactly one bead (conversation.sh). open neither
# joins it nor appends a concern to it, and beside a real conversation waiting
# in the queue it joins that one, though the two-bead task is older.
export FAKE_TWO=tk-two FAKE_CONV=tk-conv0
run_open found tk-real1 --reason "the cost question"
eq "$RC" "0" "(TWO-TRACKS) open beside a two-bead task and a queued conversation exits 0"
grep -q 'bd update tk-conv0 --if-assignee human --if-status open --append-notes Another concern joined this conversation: the cost question' <<< "$CALLS" \
  && ok "(TWO-TRACKS) the concern joins the real conversation" \
  || bad "(TWO-TRACKS) the concern joins the real conversation (calls: $CALLS)"
grep -q 'tk-two' <<< "$CALLS$OUT" \
  && bad "(TWO-TRACKS) the two-bead task is never joined or written (out: $OUT calls: $CALLS)" \
  || ok "(TWO-TRACKS) the two-bead task is neither joined nor written"
unset FAKE_CONV
run_open found tk-real1 --reason "the cost question"
eq "$RC" "0" "(TWO-TRACKS) open beside the two-bead task alone exits 0"
grep -q 'conversation tk-conv1 filed on tk-real1' <<< "$OUT" \
  && ok "(TWO-TRACKS) …and files a conversation of its own" \
  || bad "(TWO-TRACKS) a fresh conversation is filed (out: $OUT calls: $CALLS)"
grep -q 'bd update tk-two' <<< "$CALLS" \
  && bad "(TWO-TRACKS) …and appends nothing to the two-bead task (calls: $CALLS)" \
  || ok "(TWO-TRACKS) …and appends nothing to the two-bead task"
unset FAKE_TWO

# --- (UNREAD) a candidate whose own row does not read is not guessed ----------
# The inverse listing names a task that tracks the bead, but its own row, which
# says whether the bead is all it tracks, does not come back. Nothing proves it
# a conversation or not, so open files nothing and appends nothing.
export FAKE_CONV=tk-conv0 FAKE_LIST_DROPS=tk-conv0
run_open found tk-real1 --reason "the cost question"
eq "$RC" "4" "(UNREAD) a candidate whose own row does not read exits 4"
[ -z "$CALLS" ] && ok "(UNREAD) nothing is filed or appended" || bad "(UNREAD) wrote something (calls: $CALLS)"
grep -q 'could not read the conversations on tk-real1' <<< "$ERR" \
  && ok "(UNREAD) …naming the read" || bad "(UNREAD) names the read (err: $ERR)"
unset FAKE_CONV FAKE_LIST_DROPS

# --- (OPEN-JSON) --json prints one object -------------------------------------
run_open found tk-real1 --json
eq "$RC" "0" "(OPEN-JSON) a fresh file exits 0 under --json"
printf '%s' "$OUT" | jq -e '.conversation == "tk-conv1" and .subject == "tk-real1" and .filed == true' >/dev/null 2>&1 \
  && ok "(OPEN-JSON) --json names the conversation filed, filed:true" \
  || bad "(OPEN-JSON) --json object wrong for a fresh file (got: ${OUT:-<nothing>})"
export FAKE_CONV=tk-conv0
run_open found tk-real1 --json
printf '%s' "$OUT" | jq -e '.conversation == "tk-conv0" and .filed == false' >/dev/null 2>&1 \
  && ok "(OPEN-JSON) a join names the queued conversation, filed:false" \
  || bad "(OPEN-JSON) --json object wrong for a join (got: ${OUT:-<nothing>})"
unset FAKE_CONV

# --- (ALLOWDUP) --allow-duplicate files beside a queued conversation ------------
# engage passes it for a concern of its own, which is a distinct dialogue even
# when the bead has a conversation waiting.
export FAKE_CONV=tk-conv0
run_open found tk-real1 --reason "a distinct concern" --allow-duplicate
eq "$RC" "0" "(ALLOWDUP) open --allow-duplicate beside a queued conversation exits 0"
grep -q 'bd create .*--title a distinct concern' <<< "$CALLS" \
  && ok "(ALLOWDUP) a second conversation is filed, titled with the reason" \
  || bad "(ALLOWDUP) second conversation filed (calls: $CALLS)"
grep -q 'is already open' <<< "$OUT$ERR" \
  && bad "(ALLOWDUP) still joined the queued conversation" \
  || ok "(ALLOWDUP) the join is bypassed"
unset FAKE_CONV

# --- (REPLY-PART) a conversation filed whose reply the store refuses ---------
# The conversation is filed and holds the concern, so --json names it, and a
# caller that saves again knows what holds the concern.
export FAKE_WAITERS='[{"id":"tk-anchor","status":"open","dependency_type":"blocks"}]' FAKE_REPLY_REFUSED=1
run_open found tk-gate1 --reason "the question" --allow-duplicate --if-subject tk-anchor --json
eq "$RC" "4" "(REPLY-PART) a reply onto the gate the store refuses exits 4"
eq "$OUT" '{"subject":"tk-anchor","conversation":"tk-conv1","filed":true}' "(REPLY-PART) --json names the conversation it filed"
grep -q 'conversation tk-conv1 is filed on tk-anchor, but the store refused its reply onto gate tk-gate1' <<< "$ERR" \
  && ok "(REPLY-PART) …and stderr says the store refused its reply onto the gate" || bad "(REPLY-PART) message (err: $ERR)"
unset FAKE_REPLY_REFUSED

# --- (REPLY-EARLY) the conversation is answered before its reply ------------
# A caller that stops waiting while the reply onto the gate stalls, as the form
# does at its deadline, has already read which conversation holds the concern,
# and saves again onto it by its id.
export FAKE_REPLY_SEES="$TMP/out"
reset_store; export FAKE_SHOW_MODE=found
set +e
sh "$SCRIPT" open tk-gate1 --reason "the question" --allow-duplicate --if-subject tk-anchor --json >"$TMP/out" 2>"$TMP/err"; RC=$?
set -e
eq "$RC" "0" "(REPLY-EARLY) a conversation filed through a gate exits 0"
eq "$(cat "$TMP/out.at-reply" 2>/dev/null)" '{"subject":"tk-anchor","conversation":"tk-conv1","filed":true}' \
  "(REPLY-EARLY) --json named the conversation before its reply onto the gate was written"
eq "$(cat "$TMP/out")" '{"subject":"tk-anchor","conversation":"tk-conv1","filed":true}' "(REPLY-EARLY) …and answers it once"
grep -q 'bd dep add tk-conv1 tk-gate1 --type replies-to' "$FAKE_CALLS" \
  && ok "(REPLY-EARLY) …then writes the reply" || bad "(REPLY-EARLY) reply (calls: $(cat "$FAKE_CALLS"))"
unset FAKE_REPLY_SEES
rm -f "$TMP/out" "$TMP/out.at-reply"

# --- (ALLOWDUP-AGAIN) a concern a queued conversation holds is not filed again -
# A run again after one that filed the conversation and then failed lands on
# that conversation, completes its reply onto the gate, and files nothing new.
export FAKE_CONV=tk-conv0 FAKE_CONV_DESC="the question"
run_open found tk-gate1 --reason "the question" --allow-duplicate --if-subject tk-anchor --json
eq "$RC" "0" "(ALLOWDUP-AGAIN) --allow-duplicate on a concern a queued conversation holds exits 0"
grep -q '^bd create' <<< "$CALLS" \
  && bad "(ALLOWDUP-AGAIN) a second conversation was filed (calls: $CALLS)" || ok "(ALLOWDUP-AGAIN) nothing new is filed"
grep -q 'bd dep add tk-conv0 tk-gate1 --type replies-to' <<< "$CALLS" \
  && ok "(ALLOWDUP-AGAIN) its reply onto the gate is made" || bad "(ALLOWDUP-AGAIN) reply (calls: $CALLS)"
eq "$OUT" '{"subject":"tk-anchor","conversation":"tk-conv0","filed":true}' "(ALLOWDUP-AGAIN) --json names the conversation that holds the concern"
run_open found tk-gate1 --reason "another question" --allow-duplicate --if-subject tk-anchor --json
grep -q '^bd create' <<< "$CALLS" \
  && ok "(ALLOWDUP-AGAIN) a concern it does not hold is filed as its own" || bad "(ALLOWDUP-AGAIN) no create for another concern (calls: $CALLS)"
unset FAKE_CONV FAKE_CONV_DESC FAKE_WAITERS

# --- (CONVERSATION) a save again completes the conversation it names -----------
# The conversation an earlier open filed is completed by its id wherever it
# stands. Here a sitting another terminal started has taken it out of the queue,
# so the match on a queued ask passes it over and files a second one (the
# control), while --conversation adds its reply onto the gate and files nothing.
export FAKE_WAITERS='[{"id":"tk-anchor","status":"open","dependency_type":"blocks"}]'
export FAKE_CONV=tk-conv0 FAKE_CONV_DESC="the question" FAKE_CONV_STATUS=in_progress FAKE_CONV_ASSIGNEE=c-tk-conv0
run_open found tk-gate1 --reason "the question" --allow-duplicate --if-subject tk-anchor --json
grep -q '^bd create' <<< "$CALLS" \
  && ok "(CONVERSATION) control: with no --conversation, a conversation a sitting took is passed over" \
  || bad "(CONVERSATION) control: no create without --conversation (calls: $CALLS)"
run_open found tk-gate1 --reason "the question" --allow-duplicate --if-subject tk-anchor --conversation tk-conv0 --json
eq "$RC" "0" "(CONVERSATION) --conversation naming the conversation a sitting took exits 0"
grep -q '^bd create' <<< "$CALLS" \
  && bad "(CONVERSATION) a second conversation was filed (calls: $CALLS)" || ok "(CONVERSATION) nothing new is filed"
grep -q 'bd dep add tk-conv0 tk-gate1 --type replies-to' <<< "$CALLS" \
  && ok "(CONVERSATION) its reply onto the gate is made" || bad "(CONVERSATION) reply (calls: $CALLS)"
eq "$OUT" '{"subject":"tk-anchor","conversation":"tk-conv0","filed":true}' "(CONVERSATION) --json names the conversation completed"
run_open found tk-gate1 --reason "the question" --allow-duplicate --if-subject tk-anchor --conversation tk-conv0
eq "$RC" "0" "(CONVERSATION) without --json, the save again exits 0"
grep -q "conversation tk-conv0 filed on tk-anchor — the sitting c-tk-conv0 has taken it out of the operator's queue" <<< "$OUT" \
  && ok "(CONVERSATION) …saying the sitting has the conversation" || bad "(CONVERSATION) message (out: $OUT)"
grep -q 'attach tk-conv0' <<< "$OUT" \
  && ok "(CONVERSATION) …and how to return to it" || bad "(CONVERSATION) return hint (out: $OUT)"
grep -q "waiting in the operator's queue" <<< "$OUT" \
  && bad "(CONVERSATION) says a conversation a sitting took waits in the queue (out: $OUT)" || ok "(CONVERSATION) …not that it waits in the queue"
run_open found tk-gate1 --reason "another question" --allow-duplicate --if-subject tk-anchor --conversation=tk-conv0 --json
eq "$RC" "4" "(CONVERSATION) a conversation that holds another ask exits 4"
[ -z "$CALLS" ] && ok "(CONVERSATION) …writing nothing" || bad "(CONVERSATION) wrote something (calls: $CALLS)"
grep -q 'conversation tk-conv0 on tk-anchor holds another ask than this concern' <<< "$ERR" \
  && ok "(CONVERSATION) …and says so" || bad "(CONVERSATION) message (err: $ERR)"
export FAKE_CONV_STATUS=closed
run_open found tk-gate1 --reason "the question" --allow-duplicate --if-subject tk-anchor --conversation tk-conv0 --json
eq "$RC" "4" "(CONVERSATION) a conversation closed since it was filed exits 4"
[ -z "$CALLS" ] && ok "(CONVERSATION) …writing nothing" || bad "(CONVERSATION) wrote something (calls: $CALLS)"
[ -z "$OUT" ] && ok "(CONVERSATION) …with no --json answer, since it completed nothing" || bad "(CONVERSATION) --json (out: $OUT)"
grep -q 'conversation tk-conv0 is not an open conversation about tk-anchor' <<< "$ERR" \
  && ok "(CONVERSATION) …and says so" || bad "(CONVERSATION) message (err: $ERR)"
unset FAKE_CONV FAKE_CONV_DESC FAKE_CONV_STATUS FAKE_CONV_ASSIGNEE FAKE_WAITERS
set +e
OUT="$(sh "$SCRIPT" open --new-subject --rig gc-toolkit --reason "a new topic" --conversation tk-c 2>&1)"; RC=$?
set -e
eq "$RC" "2" "(CONVERSATION) --conversation beside --new-subject exits 2"
grep -q -- '--conversation completes a conversation an earlier open filed' <<< "$OUT" \
  && ok "(CONVERSATION) …saying the two cannot go together" || bad "(CONVERSATION) message (out: $OUT)"

# --- (GATE) a gate names the one bead still waiting on it ---------------------
export FAKE_WAITERS='[{"id":"tk-anchor","status":"open","dependency_type":"blocks"},{"id":"tk-done","status":"closed","dependency_type":"blocks"}]'
run_open found tk-gate1
eq "$RC" "0" "(GATE) a gate with one open bead waiting on it exits 0"
grep -q -- '--deps tracks:tk-anchor' <<< "$CALLS" \
  && ok "(GATE) the conversation tracks the waiting bead, never the gate" \
  || bad "(GATE) tracks the waiting bead (calls: $CALLS)"
grep -q -- '--deps tracks:tk-gate1' <<< "$CALLS" \
  && bad "(GATE) a conversation never tracks a gate (calls: $CALLS)" || ok "(GATE) no tracks edge onto the gate"
grep -q 'bd dep add tk-conv1 tk-gate1 --type replies-to' <<< "$CALLS" \
  && ok "(GATE) the conversation replies to the gate" || bad "(GATE) replies-to edge (calls: $CALLS)"
grep -q -- '--title Approve the rollout' <<< "$CALLS" \
  && ok "(GATE) its title is what the gate asks" || bad "(GATE) gate's title (calls: $CALLS)"
grep -q 'Answer the human gate tk-gate1' <<< "$CALLS" \
  && ok "(GATE) its ask names the gate" || bad "(GATE) ask names the gate (calls: $CALLS)"
# (GATE-TWO) a gate two open beads wait on files about the one whose wait on it
# is oldest: tk-child here, though its id sorts after tk-anchor's. A note names
# the other bead, filed with the conversation or left on one the concern joins,
# so the sitting sees each bead the answer reaches, and the ask stays what is
# asked.
export FAKE_WAITERS='[{"id":"tk-anchor","status":"open"},{"id":"tk-child","status":"in_progress"}]'
export FAKE_WAITER_ROWS='{
  "tk-anchor": {"id":"tk-anchor","issue_type":"task","status":"open","dependencies":[{"issue_id":"tk-anchor","depends_on_id":"tk-gate1","type":"blocks","created_at":"2026-11-06T07:42:23Z"}]},
  "tk-child":  {"id":"tk-child","issue_type":"task","status":"in_progress","dependencies":[{"issue_id":"tk-child","depends_on_id":"tk-gate1","type":"blocks","created_at":"2026-11-01T11:35:20Z"}]}}'
run_open found tk-gate1
eq "$RC" "0" "(GATE-TWO) a gate two open beads wait on exits 0"
grep -q -- '--deps tracks:tk-child' <<< "$CALLS" && grep -q 'bd dep add tk-conv1 tk-gate1 --type replies-to' <<< "$CALLS" \
  && ok "(GATE-TWO) …filing on the bead whose wait on it is oldest, replying to the gate" \
  || bad "(GATE-TWO) filed on the bead that has waited longest (calls: $CALLS)"
eq "$(cat "$TMP_CREATE_DESC" 2>/dev/null)" "$(printf 'Answer the human gate tk-gate1 on tk-child: Approve the rollout.\n\nGate on the waiting bead. Approve it or say why not.')" \
  "(GATE-TWO) …asking what the gate asks, and only that"
eq "$(cat "$TMP_CREATE_NOTES" 2>/dev/null)" 'Gate tk-gate1 also holds tk-anchor, which waits on the same answer.' "(GATE-TWO) …in a conversation filed with a note naming the other bead the gate holds"
grep -q 'tk-gate1 is a gate about tk-child and tk-anchor — the conversation is about tk-child, which has waited on it longest' <<< "$ERR" \
  && ok "(GATE-TWO) …saying which bead it took, and why" || bad "(GATE-TWO) names the bead it took (err: $ERR)"
run_open found tk-gate1 --if-subject tk-child --allow-duplicate --reason "is the wording right?" --json
eq "$RC" "0" "(GATE-TWO) a question for the bead the caller showed files, exit 0"
eq "$(printf '%s' "$OUT" | jq -c .)" '{"subject":"tk-child","conversation":"tk-conv1","filed":true}' "(GATE-TWO) …answering the conversation on that bead"
eq "$(cat "$TMP_CREATE_DESC" 2>/dev/null)" "is the wording right?" "(GATE-TWO) …its ask the question alone"
eq "$(cat "$TMP_CREATE_NOTES" 2>/dev/null)" 'Gate tk-gate1 also holds tk-anchor, which waits on the same answer.' "(GATE-TWO) …and its note the other bead the gate holds"
run_open found tk-gate1 --if-subject tk-anchor
eq "$RC" "4" "(GATE-TWO) a caller that showed the other bead files nothing, exit 4"
[ -z "$CALLS" ] && ok "(GATE-TWO) …nothing filed" || bad "(GATE-TWO) filed something (calls: $CALLS)"
export FAKE_CONV=tk-conv0
run_open found tk-gate1
eq "$RC" "0" "(GATE-TWO) the gate opened while the bead's conversation waits in the queue exits 0"
grep -q 'bd update tk-conv0 --if-assignee human --if-status open --append-notes Gate tk-gate1 also holds tk-anchor, which waits on the same answer.' <<< "$CALLS" \
  && ok "(GATE-TWO) …joining it with a note naming the other bead the gate holds" || bad "(GATE-TWO) the join's note (calls: $CALLS)"
grep -q 'bd create' <<< "$CALLS" && bad "(GATE-TWO) filed a second conversation (calls: $CALLS)" || ok "(GATE-TWO) …and filing none"
FAKE_CONV_DESC="$(printf 'Answer the human gate tk-gate1 on tk-child: Approve the rollout.\n\nGate on the waiting bead. Approve it or say why not.')" \
FAKE_CONV_NOTES='Gate tk-gate1 also holds tk-anchor, which waits on the same answer.' \
  run_open found tk-gate1
eq "$RC" "0" "(GATE-TWO) the gate opened again onto the conversation an earlier open filed there exits 0"
grep -q -- '--append-notes' <<< "$CALLS" && bad "(GATE-TWO) noted the other bead its note already names (calls: $CALLS)" \
  || ok "(GATE-TWO) …noting nothing, since its note already names the other bead"
grep -q 'bd create' <<< "$CALLS" && bad "(GATE-TWO) filed a second conversation (calls: $CALLS)" || ok "(GATE-TWO) …and filing none"
# (GATE-TWO-SAME-ASK) a conversation filed on the bead itself asks the question
# and names no other bead. Asked again through the gate, the question joins it:
# the conversation takes the note naming the other bead the gate holds, and no
# copy of the question it already asks.
FAKE_CONV_DESC="is the wording right?" run_open found tk-gate1 --reason "is the wording right?"
eq "$RC" "0" "(GATE-TWO-SAME-ASK) the question asked through the gate of a conversation that asks it exits 0"
[ "$(grep -c '^bd update' <<< "$CALLS" || true)" = 1 ] \
  && grep -qx 'bd update tk-conv0 --if-assignee human --if-status open --append-notes Gate tk-gate1 also holds tk-anchor, which waits on the same answer.' <<< "$CALLS" \
  && ok "(GATE-TWO-SAME-ASK) …joining it with one guarded note naming the other bead the gate holds" \
  || bad "(GATE-TWO-SAME-ASK) the join's note (calls: $CALLS)"
grep -q 'Another concern joined' <<< "$CALLS" \
  && bad "(GATE-TWO-SAME-ASK) noted the question the conversation asks (calls: $CALLS)" \
  || ok "(GATE-TWO-SAME-ASK) …and no copy of the question it asks"
grep -q 'bd dep add tk-conv0 tk-gate1 --type replies-to' <<< "$CALLS" \
  && ok "(GATE-TWO-SAME-ASK) …replying to the gate" || bad "(GATE-TWO-SAME-ASK) reply (calls: $CALLS)"
grep -q 'bd create' <<< "$CALLS" && bad "(GATE-TWO-SAME-ASK) filed a second conversation (calls: $CALLS)" || ok "(GATE-TWO-SAME-ASK) …filing none"
FAKE_CONV_DESC="is the wording right?" FAKE_CONV_NOTES='Gate tk-gate1 also holds tk-anchor, which waits on the same answer.' \
  run_open found tk-gate1 --reason "is the wording right?"
eq "$RC" "0" "(GATE-TWO-SAME-ASK) the same question again exits 0"
grep -q -- '--append-notes' <<< "$CALLS" && bad "(GATE-TWO-SAME-ASK) noted what the conversation carries (calls: $CALLS)" \
  || ok "(GATE-TWO-SAME-ASK) …noting nothing once the conversation carries the note"
FAKE_CONV_DESC="is the wording right?" run_open found tk-gate1 --reason "and the cost?"
[ "$(grep -c '^bd update' <<< "$CALLS" || true)" = 1 ] \
  && grep -q '^bd update tk-conv0 --if-assignee human --if-status open --append-notes Another concern joined this conversation: and the cost?$' <<< "$CALLS" \
  && grep -qx 'Gate tk-gate1 also holds tk-anchor, which waits on the same answer.' <<< "$CALLS" \
  && ok "(GATE-TWO-SAME-ASK) another question joined through the gate leaves one note: the concern, then the other bead" \
  || bad "(GATE-TWO-SAME-ASK) one note carrying both (calls: $CALLS)"
unset FAKE_CONV
FAKE_LIST_DROPS=tk-child run_open found tk-gate1
eq "$RC" "4" "(GATE-TWO) a read of the waits that answers without a bead's row exits 4"
[ -z "$CALLS" ] && ok "(GATE-TWO) …filing nothing" || bad "(GATE-TWO) filed something (calls: $CALLS)"
grep -q 'gate tk-gate1 holds 2 beads (tk-anchor tk-child), and when each began waiting on it could not be read' <<< "$ERR" \
  && ok "(GATE-TWO) …saying which bead it is about cannot be told" || bad "(GATE-TWO) message (err: $ERR)"
export FAKE_WAITERS='[{"id":"tk-done","status":"closed"}]'
run_open found tk-gate1
eq "$RC" "4" "(GATE-NONE) a gate nothing waits on exits 4"
[ -z "$CALLS" ] && ok "(GATE-NONE) nothing filed" || bad "(GATE-NONE) filed something (calls: $CALLS)"
grep -q 'nothing waits on gate tk-gate1' <<< "$ERR" && grep -q 'tk-done' <<< "$ERR" \
  && ok "(GATE-NONE) says nothing waits and names the bead it was about" \
  || bad "(GATE-NONE) message (err: $ERR)"
grep -q 'gc bd gate resolve tk-gate1' <<< "$ERR" \
  && ok "(GATE-NONE) …and how to clear the gate" || bad "(GATE-NONE) names the resolve (err: $ERR)"
# (IF-SUBJECT-GATE) --if-subject names the bead the caller showed for the gate.
export FAKE_WAITERS='[{"id":"tk-anchor","status":"open","dependency_type":"blocks"}]'
run_open found tk-gate1 --if-subject tk-anchor
eq "$RC" "0" "(IF-SUBJECT-GATE) --if-subject naming the bead the gate is about files, exit 0"
grep -q -- '--deps tracks:tk-anchor' <<< "$CALLS" && grep -q 'bd dep add tk-conv1 tk-gate1 --type replies-to' <<< "$CALLS" \
  && ok "(IF-SUBJECT-GATE) …on that bead, replying to the gate" || bad "(IF-SUBJECT-GATE) filed on the bead (calls: $CALLS)"
run_open found tk-gate1 --if-subject tk-shown
eq "$RC" "4" "(IF-SUBJECT-GATE) a gate about another bead than the one shown exits 4"
[ -z "$CALLS" ] && ok "(IF-SUBJECT-GATE) …filing nothing" || bad "(IF-SUBJECT-GATE) filed something (calls: $CALLS)"
grep -q 'tk-gate1 names tk-anchor in rig gc-toolkit now, not tk-shown (--if-subject). No conversation filed.' <<< "$ERR" \
  && ok "(IF-SUBJECT-GATE) …naming the bead it names now and the one shown" || bad "(IF-SUBJECT-GATE) message (err: $ERR)"
# (FROM) --from names the bead the gate was reached from, as the conversation
# form names the subject whose holds listed it: a gate two open beads wait on
# files about that bead, replying to the gate. A --from bead that does not wait
# on the gate itself is checked against what holds it, read through gctk
# ($FAKE_HOLDS): held through another bead, the gate is taken as it is without
# --from, and no longer held, or closed, or unread, it files nothing.
printf '#!/bin/sh\n[ -z "${FAKE_HOLDS_FAIL:-}" ] || exit 2\nprintf %%s "{\\"reasons\\":${FAKE_HOLDS:-[]}}"\n' > "$TMP/bin/gctk-holds"
chmod +x "$TMP/bin/gctk-holds"
export GCTK_BIN="$TMP/bin/gctk-holds" FAKE_HOLDS='[]'
HELD_THROUGH='[{"held":"gate","id":"tk-gate1","title":"Approve the rollout"}]'
export FAKE_WAITERS='[{"id":"tk-anchor","status":"open"},{"id":"tk-child","status":"in_progress"}]'
run_open found tk-gate1 --from tk-child --if-subject tk-child --allow-duplicate --reason "is the wording right?" --json
eq "$RC" "0" "(FROM) a gate two open beads wait on, opened --from one of them, exits 0"
grep -q -- '--deps tracks:tk-child' <<< "$CALLS" && grep -q 'bd dep add tk-conv1 tk-gate1 --type replies-to' <<< "$CALLS" \
  && ok "(FROM) …filing the conversation on that bead, replying to the gate" || bad "(FROM) filed on the --from bead (calls: $CALLS)"
grep -q -- '--deps tracks:tk-anchor' <<< "$CALLS" \
  && bad "(FROM) filed on the other bead waiting (calls: $CALLS)" || ok "(FROM) …and not on the other bead waiting"
eq "$(cat "$TMP_CREATE_NOTES" 2>/dev/null)" 'Gate tk-gate1 also holds tk-anchor, which waits on the same answer.' "(FROM) …with a note naming the other bead the gate holds"
eq "$(printf '%s' "$OUT" | jq -c .)" '{"subject":"tk-child","conversation":"tk-conv1","filed":true}' "(FROM) --json answers the conversation on the --from bead"
run_open found tk-gate1 --from tk-other
eq "$RC" "4" "(FROM-NOT-WAITING) --from a bead the gate does not hold exits 4"
[ -z "$CALLS" ] && ok "(FROM-NOT-WAITING) …filing nothing" || bad "(FROM-NOT-WAITING) filed something (calls: $CALLS)"
grep -q 'tk-other does not wait on gate tk-gate1 now (the beads waiting on it are tk-anchor tk-child), so the gate is not tk-other'"'"'s to answer. No conversation filed.' <<< "$ERR" \
  && ok "(FROM-NOT-WAITING) …naming the bead and the beads waiting" || bad "(FROM-NOT-WAITING) message (err: $ERR)"
FAKE_HOLDS="$HELD_THROUGH" run_open found tk-gate1 --from tk-pr
eq "$RC" "0" "(FROM-THROUGH-TWO) a gate two beads wait on, held on the --from bead only through another, exits 0"
grep -q -- '--deps tracks:tk-child' <<< "$CALLS" \
  && ok "(FROM-THROUGH-TWO) …filing on the bead whose wait on it is oldest, as without --from" \
  || bad "(FROM-THROUGH-TWO) filed on the bead that has waited longest (calls: $CALLS)"
export FAKE_WAITERS='[{"id":"tk-anchor","status":"open","dependency_type":"blocks"}]'
FAKE_HOLDS="$HELD_THROUGH" run_open found tk-gate1 --from tk-pr --if-subject tk-anchor
eq "$RC" "0" "(FROM-THROUGH) a gate held on the --from bead through the one bead waiting on it exits 0"
grep -q -- '--deps tracks:tk-anchor' <<< "$CALLS" && grep -q 'bd dep add tk-conv1 tk-gate1 --type replies-to' <<< "$CALLS" \
  && ok "(FROM-THROUGH) …filing on the bead that waits on it, as without --from" || bad "(FROM-THROUGH) filed on the waiting bead (calls: $CALLS)"
run_open found tk-gate1 --from tk-child --if-subject tk-child
eq "$RC" "4" "(FROM-GONE) a gate the --from bead has stopped waiting on exits 4, though another bead waits on it"
[ -z "$CALLS" ] && ok "(FROM-GONE) …filing nothing on the bead left waiting" || bad "(FROM-GONE) filed something (calls: $CALLS)"
grep -q 'tk-child does not wait on gate tk-gate1 now (the beads waiting on it are tk-anchor)' <<< "$ERR" \
  && ok "(FROM-GONE) …saying so" || bad "(FROM-GONE) message (err: $ERR)"
export FAKE_WAITERS='[{"id":"tk-anchor","status":"open"},{"id":"tk-child","status":"closed"}]'
FAKE_HOLDS="$HELD_THROUGH" run_open found tk-gate1 --from tk-child --if-subject tk-child
eq "$RC" "4" "(FROM-CLOSED) a --from bead that closed exits 4, whatever its holds read"
[ -z "$CALLS" ] && ok "(FROM-CLOSED) …filing nothing" || bad "(FROM-CLOSED) filed something (calls: $CALLS)"
grep -q 'tk-child does not wait on gate tk-gate1 now' <<< "$ERR" && ok "(FROM-CLOSED) …saying so" || bad "(FROM-CLOSED) message (err: $ERR)"
FAKE_HOLDS_FAIL=1 run_open found tk-gate1 --from tk-other
eq "$RC" "4" "(FROM-UNREAD) a --from bead whose holds do not read exits 4"
[ -z "$CALLS" ] && ok "(FROM-UNREAD) …filing nothing" || bad "(FROM-UNREAD) filed something (calls: $CALLS)"
grep -q 'what holds tk-other could not be read' <<< "$ERR" && ok "(FROM-UNREAD) …saying so" || bad "(FROM-UNREAD) message (err: $ERR)"
unset GCTK_BIN FAKE_HOLDS FAKE_WAITER_ROWS
set +e
OUT="$(sh "$SCRIPT" open --new-subject --rig gc-toolkit --reason "a new topic" --from tk-a 2>&1)"; RC=$?
set -e
eq "$RC" "2" "(FROM-NEW) --from beside --new-subject exits 2"
grep -q -- '--from names the bead a gate was reached from' <<< "$OUT" \
  && ok "(FROM-NEW) …saying the two cannot go together" || bad "(FROM-NEW) message (out: $OUT)"
unset FAKE_WAITERS
set +e
OUT="$(sh "$SCRIPT" open --new-subject --rig gc-toolkit --reason "a new topic" --if-subject tk-a 2>&1)"; RC=$?
set -e
eq "$RC" "2" "(IF-SUBJECT-NEW) --if-subject beside --new-subject exits 2"
grep -q -- '--if-subject names an existing subject' <<< "$OUT" \
  && ok "(IF-SUBJECT-NEW) …saying the two cannot go together" || bad "(IF-SUBJECT-NEW) message (out: $OUT)"

# --- (RETRY-WAITERS) a save again finds its conversation as the waits change --
# A save through a gate two beads wait on files the question as the
# conversation's ask and the other bead in its note, and the store refuses its
# reply onto the gate. The save again finds that conversation by the question,
# by its id and with no id, after the other bead stops waiting, and after a
# third starts, when the conversation takes the note naming the beads the gate
# holds now; another question is still refused. Each save again reads the
# conversation the first save filed, its ask and its note as the create
# carried them.
export FAKE_WAITERS='[{"id":"tk-anchor","status":"open"},{"id":"tk-child","status":"in_progress"}]'
export FAKE_WAITER_ROWS='{
  "tk-anchor": {"id":"tk-anchor","issue_type":"task","status":"open","dependencies":[{"issue_id":"tk-anchor","depends_on_id":"tk-gate1","type":"blocks","created_at":"2026-11-06T07:42:23Z"}]},
  "tk-child":  {"id":"tk-child","issue_type":"task","status":"in_progress","dependencies":[{"issue_id":"tk-child","depends_on_id":"tk-gate1","type":"blocks","created_at":"2026-11-01T11:35:20Z"}]},
  "tk-third":  {"id":"tk-third","issue_type":"task","status":"open","dependencies":[{"issue_id":"tk-third","depends_on_id":"tk-gate1","type":"blocks","created_at":"2026-11-09T09:00:00Z"}]}}'
FAKE_REPLY_REFUSED=1 run_open found tk-gate1 --allow-duplicate --if-subject tk-child --reason "is the wording right?" --json
eq "$RC" "4" "(RETRY-WAITERS) a save through the gate whose reply the store refuses exits 4"
eq "$OUT" '{"subject":"tk-child","conversation":"tk-conv1","filed":true}' "(RETRY-WAITERS) …naming the conversation it filed"
FAKE_CONV_DESC=$(cat "$TMP_CREATE_DESC" 2>/dev/null) || true
FAKE_CONV_NOTES=$(cat "$TMP_CREATE_NOTES" 2>/dev/null) || true
export FAKE_CONV=tk-conv1 FAKE_CONV_DESC FAKE_CONV_NOTES
export FAKE_WAITERS='[{"id":"tk-anchor","status":"closed"},{"id":"tk-child","status":"in_progress"}]'
run_open found tk-gate1 --allow-duplicate --if-subject tk-child --conversation tk-conv1 --reason "is the wording right?" --json
eq "$RC" "0" "(RETRY-WAITERS) the save again by its id, once the other bead stopped waiting, exits 0"
eq "$OUT" '{"subject":"tk-child","conversation":"tk-conv1","filed":true}' "(RETRY-WAITERS) …naming that conversation"
grep -q '^bd create' <<< "$CALLS" && bad "(RETRY-WAITERS) filed a second conversation (calls: $CALLS)" || ok "(RETRY-WAITERS) …filing none"
grep -q 'bd dep add tk-conv1 tk-gate1 --type replies-to' <<< "$CALLS" \
  && ok "(RETRY-WAITERS) …and completing its reply onto the gate" || bad "(RETRY-WAITERS) reply (calls: $CALLS)"
grep -q -- '--append-notes' <<< "$CALLS" && bad "(RETRY-WAITERS) noted beads the gate no longer holds (calls: $CALLS)" \
  || ok "(RETRY-WAITERS) …adding no note, since the gate holds no other bead now"
run_open found tk-gate1 --allow-duplicate --if-subject tk-child --reason "is the wording right?" --json
eq "$RC" "0" "(RETRY-WAITERS) the save again with no id exits 0"
eq "$OUT" '{"subject":"tk-child","conversation":"tk-conv1","filed":true}' "(RETRY-WAITERS) …landing on that conversation"
grep -q '^bd create' <<< "$CALLS" && bad "(RETRY-WAITERS) filed a second conversation with no id (calls: $CALLS)" || ok "(RETRY-WAITERS) …filing none"
grep -q 'bd dep add tk-conv1 tk-gate1 --type replies-to' <<< "$CALLS" \
  && ok "(RETRY-WAITERS) …and completing its reply" || bad "(RETRY-WAITERS) reply with no id (calls: $CALLS)"
run_open found tk-gate1 --allow-duplicate --if-subject tk-child --conversation tk-conv1 --reason "another question" --json
eq "$RC" "4" "(RETRY-WAITERS) another question saved again onto that conversation exits 4"
[ -z "$CALLS" ] && ok "(RETRY-WAITERS) …writing nothing" || bad "(RETRY-WAITERS) wrote something (calls: $CALLS)"
grep -q 'conversation tk-conv1 on tk-child holds another ask than this concern' <<< "$ERR" \
  && ok "(RETRY-WAITERS) …and saying it holds another ask" || bad "(RETRY-WAITERS) message (err: $ERR)"
export FAKE_WAITERS='[{"id":"tk-anchor","status":"open"},{"id":"tk-child","status":"in_progress"},{"id":"tk-third","status":"open"}]'
run_open found tk-gate1 --allow-duplicate --if-subject tk-child --conversation tk-conv1 --reason "is the wording right?" --json
eq "$RC" "0" "(RETRY-WAITERS) the save again by its id, once a third bead waits too, exits 0"
grep -q '^bd create' <<< "$CALLS" && bad "(RETRY-WAITERS) filed a second conversation (calls: $CALLS)" || ok "(RETRY-WAITERS) …filing none"
grep -qx 'bd update tk-conv1 --append-notes Gate tk-gate1 also holds tk-anchor and tk-third, which wait on the same answer.' <<< "$CALLS" \
  && ok "(RETRY-WAITERS) …and noting the beads the gate holds now" || bad "(RETRY-WAITERS) the note (calls: $CALLS)"
unset FAKE_CONV FAKE_CONV_DESC FAKE_CONV_NOTES FAKE_WAITERS FAKE_WAITER_ROWS

# --- (MISSING) a typo must file NOTHING ----------------------------------------
run_open missing tk-nope1
eq "$RC" "4" "(MISSING) an unresolvable id exits 4 (verb runtime failure)"
[ -z "$CALLS" ] \
  && ok "(MISSING) NO conversation created or wired — nothing filed" \
  || bad "(MISSING) filed something for a nonexistent bead (calls: $CALLS)"
grep -q 'bead not found' <<< "$ERR" \
  && ok "(MISSING) says 'bead not found'" || bad "(MISSING) message (err: $ERR)"
grep -q "tk-nope1" <<< "$ERR" \
  && ok "(MISSING) names the offending id" || bad "(MISSING) message names the id (err: $ERR)"
# The not-found payload is an OBJECT, so a `.[]?|.id` probe would make jq error
# out rather than answer cleanly. Assert the gate never mistakes that for a
# resolved subject — i.e. it fails closed on the shape it meets in production.
grep -q 'filed on' <<< "$OUT" \
  && bad "(MISSING) the {\"error\":…} object read as a resolved subject" \
  || ok "(MISSING) the {\"error\":…} object never reads as resolved"
# --- (MISMATCH) resolving to a DIFFERENT bead is not a resolution --------------
run_open mismatch tk-typo9
eq "$RC" "4" "(MISMATCH) an answer for another bead exits 4"
[ -z "$CALLS" ] \
  && ok "(MISMATCH) nothing filed for a near-miss id" || bad "(MISMATCH) filed on a near-miss (calls: $CALLS)"

# --- (NORIG) an unknown id prefix ---------------------------------------------
run_open missing zz-1234
eq "$RC" "4" "(NORIG) an id whose prefix matches no rig exits 4"
[ -z "$CALLS" ] && ok "(NORIG) nothing filed" || bad "(NORIG) filed something (calls: $CALLS)"
grep -q "prefix 'zz' matches no rig" <<< "$ERR" \
  && ok "(NORIG) names the unmatched prefix (the actionable diagnostic)" \
  || bad "(NORIG) message names the prefix (err: $ERR)"

# --- (DOWN) a wedged data plane is not a typo ---------------------------------
run_open down tk-real1
eq "$RC" "4" "(DOWN) an empty answer exits 4 (fail closed — no conversation on an unverified subject)"
[ -z "$CALLS" ] && ok "(DOWN) nothing filed" || bad "(DOWN) filed on an unverified subject (calls: $CALLS)"
grep -q 'could not verify' <<< "$ERR" \
  && ok "(DOWN) says 'could not verify', not 'bead not found'" \
  || bad "(DOWN) a data-plane outage must not be reported as a typo (err: $ERR)"

# --- (DBERROR) an error payload is not a missing bead -------------------------
# The failure mode this separates: a refused Dolt connection answers on the same
# error channel as not-found. Calling that "bead not found" sends the operator
# hunting a typo while the data plane is down.
run_open dberror tk-real1
eq "$RC" "4" "(DBERROR) an error payload exits 4 (fail closed)"
[ -z "$CALLS" ] && ok "(DBERROR) nothing filed" || bad "(DBERROR) filed on an unverified subject (calls: $CALLS)"
grep -q 'could not verify' <<< "$ERR" \
  && ok "(DBERROR) reported as unverifiable, not as a typo" \
  || bad "(DBERROR) a non-not-found error must not read as 'bead not found' (err: $ERR)"
grep -q 'connection refused' <<< "$ERR" \
  && ok "(DBERROR) surfaces the underlying error to the operator" \
  || bad "(DBERROR) message carries the underlying error (err: $ERR)"

# --- (CTRLCHR) invalid --json must not read as missing ------------------------
# Control chars in a bead's notes break `jq` outright; a real bead reported as
# "not found" would send the operator hunting a typo that does not exist.
run_open ctrlchr tk-real1
eq "$RC" "0" "(CTRLCHR) a real bead with control chars in its payload still resolves"
grep -q 'bd create' <<< "$CALLS" \
  && ok "(CTRLCHR) the conversation is filed normally" || bad "(CTRLCHR) conversation filed (err: $ERR)"

# --- (CLOSED) a settled DONE-band item is not open work -----------------------
# The subject EXISTS but has closed, so the existence gate passes and the pick
# would otherwise file a fresh "operator pick" conversation on it — the loop by
# which a settled question gets re-engaged as a new ask. A
# closed subject here is genuinely settled (a superseded predecessor was already
# redirected to its live successor), so the pick fails closed and files nothing.
run_open closed tk-clsd1
eq "$RC" "4" "(CLOSED) a closed subject exits 4 (no fresh conversation on a settled DONE row)"
grep -q 'is closed' <<< "$ERR" \
  && ok "(CLOSED) the message names the subject as closed" || bad "(CLOSED) message (err: $ERR)"
if grep -q 'bd create' <<< "$CALLS"; then
  bad "(CLOSED) nothing is filed on a closed subject" "found a bd create (calls: $CALLS)"
else
  ok "(CLOSED) nothing is filed on a closed subject"
fi

# --- (NOCONVERSE) a bead whose rig carries no converse takes no conversation --
# A conversation is filed in its subject's store, and only a converse sitting in
# the subject's rig can take it up. The city store's rig carries no converse
# template in the roster, so a conversation on a city-store bead would wait in
# the operator's queue for good. open refuses it before any write, as engage
# refuses the bead (gc-helm-engage.test.sh, NOCONVERSE), and says where the
# question goes instead. The positive control is (EXISTS), whose rig carries
# converse in the same roster.
run_open found hq-subj
eq "$RC" "4" "(NOCONVERSE) a city-store bead exits 4"
[ -z "$CALLS" ] && ok "(NOCONVERSE) …writing nothing" || bad "(NOCONVERSE) wrote something (calls: $CALLS)"
grep -q "its rig 'mycity' (/nonexistent-city) carries no converse template" <<< "$ERR" \
  && ok "(NOCONVERSE) …saying why" || bad "(NOCONVERSE) names the rig with no converse template (err: $ERR)"
grep -q 'No conversation filed' <<< "$ERR" \
  && ok "(NOCONVERSE) …and that nothing was filed" || bad "(NOCONVERSE) says nothing was filed (err: $ERR)"
grep -q 'human-gate.sh" --subject hq-subj' <<< "$ERR" && grep -q "mayor's sitting: gc-helm mayor" <<< "$ERR" \
  && ok "(NOCONVERSE) …and where the question goes instead: a human gate the operator answers on the board, or the mayor's sitting" \
  || bad "(NOCONVERSE) names a human gate and the mayor's sitting (err: $ERR)"
# A conversation already waiting on the bead takes no concern either.
export FAKE_CONV=hq-conv0
run_open found hq-subj --reason "the cost question"
eq "$RC" "4" "(NOCONVERSE) a city-store bead with a conversation waiting on it exits 4"
[ -z "$CALLS" ] && ok "(NOCONVERSE) …joining nothing to that conversation" || bad "(NOCONVERSE) joined the waiting conversation (calls: $CALLS)"
unset FAKE_CONV
# A city-store gate is about a city-store bead, so it is refused on that bead.
# The refusal is the first line open prints, ahead of the line naming the gate's
# bead, because the board shows a refused open by its first line (refusalLine in
# services/helm/internal/server/actuate.go).
export FAKE_WAITERS='[{"id":"hq-subj","status":"open","dependency_type":"blocks"}]'
run_open found hq-gate1
eq "$RC" "4" "(NOCONVERSE) a city-store gate about a city-store bead exits 4"
[ -z "$CALLS" ] && ok "(NOCONVERSE) …writing nothing" || bad "(NOCONVERSE) wrote something for the gate (calls: $CALLS)"
grep -q "no converse sitting can hold a conversation on hq-subj: its rig 'mycity' (/nonexistent-city) carries no converse template" <<< "$(printf '%s\n' "$ERR" | head -n 1)" \
  && ok "(NOCONVERSE) …its first line saying why, about the bead the gate holds" \
  || bad "(NOCONVERSE) the refusal is the first line (err: $ERR)"
grep -q "Gate hq-gate1 waits on the board, on hq-subj's row, where the operator answers it. They can also answer it in the mayor's sitting: gc-helm mayor" <<< "$ERR" \
  && ok "(NOCONVERSE) …and that the operator answers the gate on the board, or in the mayor's sitting" \
  || bad "(NOCONVERSE) names the gate on the board and the mayor's sitting (err: $ERR)"
unset FAKE_WAITERS

# --- (ORDER static) the existence gate precedes the create ---------------------
# Placement is the invariant, not just presence: a check that ran after the
# create would leave behind the conversation it exists to refuse.
# `|| true`: with `pipefail`, a grep that finds NOTHING — exactly the regression
# this case exists to catch — would otherwise kill the run under `set -e` before
# it could report, turning a legible failure into a silent early exit.
GATE_LINE="$(grep -n '# >>> open-subject-exists' "$SCRIPT" | head -n1 | cut -d: -f1 || true)"
CREATE_LINE="$(awk '/^cmd_open\(\)/{f=1} f && /gc bd create -t task/{print NR; exit}' "$SCRIPT")"
if [ -n "$GATE_LINE" ] && [ -n "$CREATE_LINE" ] && [ "$GATE_LINE" -lt "$CREATE_LINE" ]; then
  ok "(ORDER) the existence gate precedes the create (line $GATE_LINE < $CREATE_LINE)"
else
  bad "(ORDER) gate must precede the create (gate=${GATE_LINE:-absent} create=${CREATE_LINE:-absent})"
fi

# --- (BLURB) --reason / --body say what the sitting is actually for -----------
# The default wording ("operator pick from the board") is true of the board
# picker and false of every other caller, and the body is not decoration: it is
# the conversation's ask, written at filing time and read at CLAIM time as the
# converse session's brief. Two knobs because the default is two — a short
# title and a longer ask — so one flag driving both would bloat titles or
# starve asks.
reset_store
export FAKE_SHOW_MODE=found
set +e
sh "$SCRIPT" open tk-real1 --reason "operator-origin topic intake" \
   --body "Rebuild what context exists, prep, and hold." >/dev/null 2>&1
set -e
CALLS="$(cat "$FAKE_CALLS")"
grep -q 'bd create .*--title operator-origin topic intake' <<< "$CALLS" \
  && ok "(BLURB) --reason is the title" || bad "(BLURB) title (calls: $CALLS)"
grep -q -- '-d Rebuild what context exists' <<< "$CALLS" \
  && ok "(BLURB) --body becomes the ask" || bad "(BLURB) body (calls: $CALLS)"
grep -q 'operator pick from the board' <<< "$CALLS" \
  && bad "(BLURB) the stock wording must not survive an override" || ok "(BLURB) no stock wording left over"
# --reason alone must not leave a stock body contradicting a custom title.
reset_store
set +e
sh "$SCRIPT" open tk-real1 --reason "operator-origin topic intake" >/dev/null 2>&1
set -e
CALLS="$(cat "$FAKE_CALLS")"
grep -q 'operator pick from the board' <<< "$CALLS" \
  && bad "(BLURB) --reason alone left the stock body (calls: $CALLS)" \
  || ok "(BLURB) --reason alone carries into the body too"
# Still fails closed on a flag with no value, and on a second bead-id.
set +e; sh "$SCRIPT" open tk-real1 --reason >/dev/null 2>&1; RC=$?; set -e
eq "$RC" "2" "(BLURB) --reason with no value is a usage error"
set +e; sh "$SCRIPT" open tk-real1 tk-real2 >/dev/null 2>&1; RC=$?; set -e
eq "$RC" "2" "(BLURB) two bead-ids is a usage error"

# --- (LONGREASON) a reason past the headline cap yields a bounded title --------
# open caps the title at a board headline and keeps the FULL reason in the
# body, so a reason longer than bd's title cap still files. The marker sits past
# the cap: it must be ABSENT from the bounded title and PRESENT in the preserved
# body.
LONG_HEAD="$(printf 'A%.0s' $(seq 1 300))"
LONG_REASON="${LONG_HEAD}ZZTAILZZ"
reset_store
export FAKE_SHOW_MODE=found
set +e
sh "$SCRIPT" open tk-real1 --reason "$LONG_REASON" >/dev/null 2>"$TMP/err"; RC=$?
set -e
CALLS="$(cat "$FAKE_CALLS")"
eq "$RC" "0" "(LONGREASON) a reason past the cap still files the conversation"
# The stub flattens argv; the title is what sits between `--title ` and ` -d `.
TITLE="${CALLS#*--title }"; TITLE="${TITLE%% -d *}"
case "$TITLE" in
  *ZZTAILZZ*) bad "(LONGREASON) the title still carries the full reason, unbounded (title: $TITLE)" ;;
  *…*)        ok "(LONGREASON) the title is truncated to a bounded headline (ends with …)" ;;
  *)          bad "(LONGREASON) the title was neither bounded nor ellipsized (title: $TITLE)" ;;
esac
case "$CALLS" in
  *ZZTAILZZ*) ok "(LONGREASON) the full reason is preserved in the ask" ;;
  *)          bad "(LONGREASON) the full reason was lost from the body (calls: $CALLS)" ;;
esac

# --- (WIDEREASON) a reason in 4-byte characters still fits bd's byte cap ------
# bd caps a title at 500 BYTES, so a tail at the codepoint cap overruns it when
# every character is 4 bytes wide; the headline is cut to a byte budget too.
reset_store
set +e
sh "$SCRIPT" open tk-real1 --reason "$(printf '\360\237\230\200%.0s' $(seq 1 200))" >/dev/null 2>"$TMP/err"; RC=$?
set -e
CALLS="$(cat "$FAKE_CALLS")"
eq "$RC" "0" "(WIDEREASON) a reason in 4-byte characters still files the conversation"
TITLE="${CALLS#*--title }"; TITLE="${TITLE%% -d *}"
TITLE_BYTES=$(printf '%s' "$TITLE" | wc -c)
if [ "$TITLE_BYTES" -le 500 ]; then
  ok "(WIDEREASON) the title fits bd's 500-byte cap ($TITLE_BYTES bytes)"
else
  bad "(WIDEREASON) the title overruns bd's 500-byte cap ($TITLE_BYTES bytes)"
fi

# --- (CREATEFAIL) a real create failure surfaces bd's error, not a jq crash ----
# bd reports a failed create as an {"error":…} object, and the subject bead has
# already resolved by this point. open surfaces bd's own message for such a
# failure, rather than a jq indexing error or a misleading "does it exist?" that
# blames a missing subject.
reset_store
export FAKE_SHOW_MODE=found
set +e
FAKE_CREATE_ERROR='validation failed: title must be 500 characters or less (got 512)' \
  sh "$SCRIPT" open tk-real1 --reason "a short reason" 2>"$TMP/err" >/dev/null; RC=$?
set -e
ERR="$(cat "$TMP/err")"
eq "$RC" "4" "(CREATEFAIL) a create failure exits 4"
grep -q 'title must be 500 characters or less' <<< "$ERR" \
  && ok "(CREATEFAIL) bd's own error is surfaced to the operator" \
  || bad "(CREATEFAIL) bd's error not surfaced (err: $ERR)"
grep -q 'does it exist' <<< "$ERR" \
  && bad "(CREATEFAIL) still prints the misleading '(does it exist?)' (err: $ERR)" \
  || ok "(CREATEFAIL) no misleading '(does it exist?)'"
grep -qi 'cannot index object' <<< "$ERR" \
  && bad "(CREATEFAIL) a raw jq error leaked to the operator (err: $ERR)" \
  || ok "(CREATEFAIL) no raw jq error leaked"

# --- (RIGTIMEOUT) the rig-enumeration bound is the pack's one, and tunable -----
# `gc rig list` can take seconds to answer in a loaded city, and a bound it
# overruns makes open exit 3 having filed nothing. That is harmless for the
# board's open route, but operator-intake.sh's topic path creates the subject bead
# before open runs, so a timeout there leaves that bead with no conversation.
# enumerate_rigs reads through rig-map.sh, bounded by GC_RIG_LIST_TIMEOUT.
mkdir -p "$TMP/slowbin"
{ printf '#!%s\n' "${BASH:-/usr/bin/env bash}"; cat; } > "$TMP/slowbin/gc" <<'SLOW'
case "$1 ${2:-}" in
  "rig list")  sleep 2; jq -n '{rigs:[{name:"gc-toolkit", path:"/nonexistent-rig", prefix:"tk"}]}' ;;
  "bd show")   jq -n --arg i "$3" '[{id:$i, title:"a real bead"}]' ;;
  "bd list")
    case " $* " in
      *" --id "*)
        _p=""; _c=""; for a in "$@"; do [ "$_p" = --id ] && _c="$a"; _p="$a"; done
        jq -n --arg c "$_c" --arg s "$(cat "$TMP_SUBJ" 2>/dev/null)" \
          '[{id:$c, issue_type:"task", status:"open", assignee:"human", dependencies:[{issue_id:$c, depends_on_id:$s, type:"tracks"}]}]'
        exit 0 ;;
    esac
    printf '[]\n' ;;
  "bd dep")
    case "$3" in list) printf '[]\n' ;; *) printf 'bd dep %s\n' "$*" >> "$FAKE_CALLS" ;; esac ;;
  "bd create")
    printf 'bd create %s\n' "$*" >> "$FAKE_CALLS"
    _p=""; for a in "$@"; do [ "$_p" = --deps ] && printf '%s' "${a#tracks:}" > "$TMP_SUBJ"; _p="$a"; done
    jq -n '{id:"tk-conv1"}' ;;
  "bd update") printf 'bd update %s\n' "$*" >> "$FAKE_CALLS" ;;
esac
exit 0
SLOW
chmod +x "$TMP/slowbin/gc"
: > "$FAKE_CALLS"
set +e
PATH="$TMP/slowbin:$PATH" GC_RIG_LIST_TIMEOUT=1 sh "$SCRIPT" open tk-slow1 >/dev/null 2>&1; RC=$?
set -e
eq "$RC" "3" "(RIGTIMEOUT) a bound shorter than the answer still fails closed"
eq "$(cat "$FAKE_CALLS")" "" "(RIGTIMEOUT) and files nothing when it does"
: > "$FAKE_CALLS"
set +e
PATH="$TMP/slowbin:$PATH" GC_RIG_LIST_TIMEOUT=10 sh "$SCRIPT" open tk-slow1 >/dev/null 2>&1; RC=$?
set -e
eq "$RC" "0" "(RIGTIMEOUT) a generous bound rides out a slow gc rig list"
grep -q 'bd create' <<< "$(cat "$FAKE_CALLS")" \
  && ok "(RIGTIMEOUT) and the conversation is filed" || bad "(RIGTIMEOUT) conversation filed"

# --- (RIGWHY) enumerate_rigs names WHICH failure it hit ----------------------
# Every unhappy reading of `gc rig list` exits 3 having filed nothing, with a
# message that names its own cause: a timeout kill, a non-zero exit, an empty
# answer, output that is not JSON, JSON with no '.rigs' array, or a city that
# genuinely has no rigs. Each calls for a different operator move, and behind
# the web board's open button the exit code plus that message is the ENTIRE
# signal the browser gets.
#
# Each case below drives ONE cause through the real script and asserts the
# message names that cause. (DISTINCT) requires the messages to be pairwise
# different, so no two causes share one.
mkdir -p "$TMP/rigbin"
{ printf '#!%s\n' "${BASH:-/usr/bin/env bash}"; cat; } > "$TMP/rigbin/gc" <<'RIGSTUB'
if [ "$1 ${2:-}" = "rig list" ]; then
  case "${RIGMODE:-}" in
    slow)     sleep 3; jq -n '{rigs:[{name:"gc-toolkit",path:"/nonexistent-rig",prefix:"tk"}]}' ;;
    exitfail) echo "dial tcp 127.0.0.1:3307: connect: connection refused" >&2; exit 7 ;;
    empty)    : ;;                                  # exit 0, prints NOTHING
    notjson)  echo "warning: rebuilding stale rig cache" ;;
    shape)    jq -n '{other:[]}' ;;                 # valid JSON, no .rigs
    rigless)  jq -n '{rigs:[]}' ;;                  # valid, correct, and empty
    ok)       jq -n '{rigs:[{name:"gc-toolkit",path:"/nonexistent-rig",prefix:"tk"}]}' ;;
  esac
  exit 0
fi
case "$1 ${2:-} ${3:-}" in
  "bd dep list") printf '[]\n'; exit 0 ;;
esac
case "$1 ${2:-}" in
  "bd show") jq -n --arg i "$3" '[{id:$i, title:"a real bead", status:"open"}]'; exit 0 ;;
  "bd list")
    case " $* " in
      *" --id "*)
        _p=""; _c=""; for a in "$@"; do [ "$_p" = --id ] && _c="$a"; _p="$a"; done
        jq -n --arg c "$_c" --arg s "$(cat "$TMP_SUBJ" 2>/dev/null)" \
          '[{id:$c, issue_type:"task", status:"open", assignee:"human", dependencies:[{issue_id:$c, depends_on_id:$s, type:"tracks"}]}]'
        exit 0 ;;
    esac
    printf '[]\n'; exit 0 ;;
esac
printf '%s %s\n' "$1" "${2:-}" >> "$FAKE_CALLS"
case "$1 ${2:-}" in
  "bd create")
    _p=""; for a in "$@"; do [ "$_p" = --deps ] && printf '%s' "${a#tracks:}" > "$TMP_SUBJ"; _p="$a"; done
    jq -n '{id:"tk-conv9"}' ;;
esac
exit 0
RIGSTUB
chmod +x "$TMP/rigbin/gc"

# Drive one cause; capture stderr and status. Bound is 1s so (TIMEOUT) is quick.
rigwhy() {
  : > "$FAKE_CALLS"
  set +e
  RIGWHY_ERR=$(PATH="$TMP/rigbin:$PATH" RIGMODE="$1" GC_RIG_LIST_TIMEOUT="${2:-30}" \
    sh "$SCRIPT" open tk-any1 2>&1 >/dev/null)
  RIGWHY_RC=$?
  set -e
}
# says <mode> <bound> <substring> <label> — the message names this cause, the
# script still fails closed on 3, and nothing was filed on the way out.
says() {
  rigwhy "$1" "$2"
  case "$RIGWHY_ERR" in
    *"$3"*) ok "(RIGWHY) $4" ;;
    *)      bad "(RIGWHY) $4 — got: $RIGWHY_ERR" ;;
  esac
  eq "$RIGWHY_RC" "3" "(RIGWHY) …and still exits 3 ($4)"
  eq "$(cat "$FAKE_CALLS")" "" "(RIGWHY) …having filed nothing ($4)"
}

says slow     1  "did not answer within 1s and was killed" "a timeout kill says it timed out, and names the bound"
says exitfail 30 "exited 7"                                "a non-zero gc exit reports the status"
says exitfail 30 "connection refused"                      "…and carries gc's own stderr, instead of discarding it"
says empty    30 "exited 0 but printed nothing"            "a silent empty answer is not read as an empty city"
says notjson  30 "is not JSON"                             "unparseable output says so, rather than 'returned nothing'"
says shape    30 "no '.rigs' array"                        "valid JSON of the wrong shape is a gc contract change"
says rigless  30 "no rigs in this city"                    "a genuinely rigless city is reported as a CITY state"

# (DISTINCT) no two causes share a message: collect every cause's message, its
# lines joined into one, and require as many unique messages as there are
# causes.
: > "$TMP/rigmsgs"
for m in slow exitfail empty notjson shape rigless; do
  if [ "$m" = slow ]; then rigwhy "$m" 1; else rigwhy "$m" 30; fi
  printf '%s\n' "$(printf '%s' "$RIGWHY_ERR" | tr '\n' ' ')" >> "$TMP/rigmsgs"
done
NUNIQ=$(sort -u "$TMP/rigmsgs" | wc -l | tr -d ' ')
eq "$NUNIQ" "6" "(RIGWHY-DISTINCT) six causes produce six different sentences"

# The rigless message must NOT accuse the data plane — that is the wrong move
# for a city that answered correctly.
rigwhy rigless 30
case "$RIGWHY_ERR" in
  *"gc doctor"*|*Dolt*) bad "(RIGWHY-DISTINCT) an empty city is blamed on the data plane: $RIGWHY_ERR" ;;
  *)                    ok  "(RIGWHY-DISTINCT) an empty city is not blamed on the data plane" ;;
esac
# …and the happy path still works through the same stub, so none of the cause
# checks fire on a good answer.
rigwhy ok 30
eq "$RIGWHY_RC" "0" "(RIGWHY) a well-formed rig list still enumerates and files"

# MUTATION CHECK (static): enumerate_rigs keeps the read's exit status. Match
# the ASSIGNMENT lines only, bounded to the function body: a check anchored on a
# comment passes whatever the code does. Anchor guards to code, never to prose.
grep -q '|| true' < <(awk '/^enumerate_rigs\(\)/{f=1} f&&/^\}/{f=0} f&&/rigs_raw=\$\(/' "$SCRIPT") \
  && bad "(RIGWHY-EVIDENCE) '|| true' is back — the exit status is discarded again" \
  || ok "(RIGWHY-EVIDENCE) the exit status is kept, not swallowed by '|| true'"

# --- (RESOLVE) the subject resolver: PR ref / superseded id -> live bead ------
# A PR reference or a settled (closed and superseded) bead id resolves to the
# LIVE bead that owns the work, by metadata and the graph and never by a title,
# before a conversation is filed on it. These cases drive the REAL cmd_open over
# a stub whose `bd show` is id-aware, so a supersede chain and a live bead read
# differently, and whose `bd list` answers the PR search. They assert the
# conversation is filed on the RESOLVED bead (its tracks edge), and that an
# unresolvable or ambiguous reference files nothing.
mkdir -p "$TMP/resbin"
{ printf '#!%s\n' "${BASH:-/usr/bin/env bash}"; cat; } > "$TMP/resbin/gc" <<'RESGC'
# One rig, prefix tk, with a real .beads store (created below as $RESRIG) so the
# resolver can pin --db for its cross-store PR search; the stub ignores the --db
# value and answers by argv pattern. `bd show` branches on the id so a supersede
# chain and a live bead read differently; `bd list` answers the PR search (which
# carries `blocked` in --status), a supersede chain's edge (--id of a settled
# bead, as bd's list row carries it), and the read-back of the conversation a
# create filed (any other --id).
# succ_of <id> — the bead a settled fixture's supersedes edge names, or nothing.
succ_of() {
  case "$1" in
    tk-pred|tk-mid) echo tk-succ ;; tk-pred2) echo tk-gone ;; tk-head) echo tk-mid ;;
    tk-cyc1) echo tk-cyc2 ;; tk-cyc2) echo tk-cyc1 ;;
  esac
}
settled() { jq -n --arg i "$1" --arg s "$(succ_of "$1")" '[{id:$i, status:"closed", metadata:{}, dependencies:[{id:$s, dependency_type:"supersedes"}]}]'; }
# A closed gate whose successor only its list row names, the way bd's listing
# hides a gate unless --include-gates lifts that, whatever the --id names; and
# closed beads whose list read goes wrong after their show answered.
closed_row() { jq -n --arg i "$1" '[{id:$i, status:"closed", metadata:{}}]'; }
case "$1 ${2:-}" in
  "rig list")
    jq -n '{rigs:[{name:"gc-toolkit", path:env.RESRIG, prefix:"tk"}]}' ;;
  "bd show")
    case "$3" in
      tk-pred|tk-pred2|tk-head|tk-mid|tk-cyc1|tk-cyc2) settled "$3" ;;
      tk-oldgate) jq -n '[{id:"tk-oldgate", status:"closed", issue_type:"gate", await_type:"human", metadata:{}}]' ;;
      tk-oldinfra|tk-oldtmpl|tk-listfail|tk-listjunk|tk-listerr|tk-listgone|tk-settled) closed_row "$3" ;;
      tk-succ)    jq -n '[{id:"tk-succ",   status:"open",   title:"the live successor"}]' ;;
      tk-live1)   jq -n '[{id:"tk-live1",  status:"open",   title:"a live bead"}]' ;;
      tk-prbead)  jq -n '[{id:"tk-prbead", status:"open",   title:"the PR anchor"}]' ;;
      tk-prbead2) jq -n '[{id:"tk-prbead2",status:"open",   title:"another PR anchor"}]' ;;
      tk-rework)  jq -n '[{id:"tk-rework", status:"open",   title:"a rework of a PR anchor"}]' ;;
      tk-defbead) jq -n '[{id:"tk-defbead",status:"deferred",title:"a deferred PR anchor"}]' ;;
      *)          printf '{"error":"no issues found"}\n'; exit 1 ;;
    esac ;;
  "bd list")
    case " $* " in
      *" --id "*)
        _p=""; _c=""; for a in "$@"; do [ "$_p" = --id ] && _c="$a"; _p="$a"; done
        if [ -n "$(succ_of "$_c")" ]; then
          jq -n --arg i "$_c" --arg s "$(succ_of "$_c")" '[{id:$i, status:"closed", dependencies:[{issue_id:$i, depends_on_id:$s, type:"supersedes"}]}]'
          exit 0
        fi
        case "$_c" in
          tk-oldgate)
            case " $* " in
              *" --include-gates "*) jq -n '[{id:"tk-oldgate", status:"closed", issue_type:"gate", dependencies:[{issue_id:"tk-oldgate", depends_on_id:"tk-succ", type:"supersedes"}]}]' ;;
              *) printf '[]' ;;
            esac
            exit 0 ;;
          tk-oldinfra|tk-oldtmpl)
            case "$_c:$* " in
              tk-oldinfra:*" --include-infra "*|tk-oldtmpl:*" --include-templates "*)
                jq -n --arg i "$_c" '[{id:$i, status:"closed", dependencies:[{issue_id:$i, depends_on_id:"tk-succ", type:"supersedes"}]}]' ;;
              *) printf '[]' ;;
            esac
            exit 0 ;;
          tk-listfail) echo "bd: database is locked" >&2; exit 1 ;;
          tk-listjunk) printf 'not json at all'; exit 0 ;;
          tk-listerr)  printf '{"error":"database is locked"}'; exit 0 ;;
          tk-listgone) printf '[]'; exit 0 ;;
          tk-settled)  closed_row tk-settled; exit 0 ;;
        esac
        jq -n --arg c "$_c" --arg s "$(cat "$TMP_SUBJ" 2>/dev/null)" \
          '[{id:$c, issue_type:"task", status:"open", assignee:"human", dependencies:[{issue_id:$c, depends_on_id:$s, type:"tracks"}]}]'
        exit 0 ;;
    esac
    case "$*" in
      # The resolver's PR search carries the full live-status set
      # (open,in_progress,blocked,deferred,hooked,pinned). FAKE_DEFERRED_ROWS
      # models an anchor only a query carrying `deferred` can see, and falls
      # back to the ordinary PR rows when unset. A query carrying `blocked`
      # without `deferred` sees only the ordinary rows, so a resolver on that
      # narrower set fails RESOLVE-PR-DEFERRED while every other PR case passes.
      *deferred*) printf '%s' "${FAKE_DEFERRED_ROWS:-${FAKE_PR_ROWS:-[]}}" ;;
      *blocked*)  printf '%s' "${FAKE_PR_ROWS:-[]}" ;;
      *)          printf '[]' ;;
    esac ;;
  "bd dep")
    case "$3" in list) printf '[]\n' ;; *) printf 'bd dep %s\n' "$*" >> "$FAKE_CALLS" ;; esac ;;
  "bd create")
    printf 'bd create %s\n' "$*" >> "$FAKE_CALLS"
    _p=""; for a in "$@"; do [ "$_p" = --deps ] && printf '%s' "${a#tracks:}" > "$TMP_SUBJ"; _p="$a"; done
    jq -n '{id:"tk-convR"}' ;;
  "bd update") printf 'bd update %s\n' "$*" >> "$FAKE_CALLS" ;;
esac
exit 0
RESGC
chmod +x "$TMP/resbin/gc"
# The rig's ledger must exist as a real .beads dir: the resolver fails closed on
# any listed rig it cannot pin with --db, so a no-.beads path would refuse every
# PR resolution below rather than exercise it.
mkdir -p "$TMP/resrig/.beads"
export RESRIG="$TMP/resrig"
# FAKE_DEFERRED_ROWS is left UNSET by default, so the PR search falls back to
# FAKE_PR_ROWS for every case but the deferred one, which exports it to model an
# anchor only a query carrying `deferred` sees.
export FAKE_PR_ROWS='[]'

# run_resolve <arg> [args...] -> RC/OUT/ERR/CALLS via the id-aware resbin stub.
run_resolve() {
    reset_store
    set +e
    OUT="$(PATH="$TMP/resbin:$PATH" sh "$SCRIPT" open "$@" 2>"$TMP/err")"; RC=$?
    set -e
    ERR="$(cat "$TMP/err")"; CALLS="$(cat "$FAKE_CALLS")"
}

# (RESOLVE-SUPERSEDE) a closed+superseded id files on the SUCCESSOR, said aloud.
FAKE_PR_ROWS='[]'; run_resolve tk-pred
eq "$RC" "0" "(RESOLVE-SUPERSEDE) a closed+superseded id resolves and files"
grep -q -- '--deps tracks:tk-succ' <<< "$CALLS" \
  && ok "(RESOLVE-SUPERSEDE) the conversation is filed on the live successor" \
  || bad "(RESOLVE-SUPERSEDE) the conversation tracks the successor (calls: $CALLS)"
grep -q -- '--deps tracks:tk-pred' <<< "$CALLS" \
  && bad "(RESOLVE-SUPERSEDE) filed on the dead predecessor" \
  || ok "(RESOLVE-SUPERSEDE) never files on the predecessor"
grep -q 'tk-pred is closed and superseded' <<< "$ERR" \
  && ok "(RESOLVE-SUPERSEDE) announces the redirect — never silent" \
  || bad "(RESOLVE-SUPERSEDE) redirect not announced (err: $ERR)"

# (IF-SUBJECT) --if-subject is the subject the caller showed. A reference
# superseded since names another bead, so open files nothing and says so last,
# the line the conversation form shows; one that names the subject still files.
FAKE_PR_ROWS='[]'; run_resolve tk-pred --if-subject tk-pred
eq "$RC" "4" "(IF-SUBJECT) a reference superseded since the caller showed it exits 4"
[ -z "$CALLS" ] && ok "(IF-SUBJECT) …filing nothing, on the successor or the predecessor" || bad "(IF-SUBJECT) filed something (calls: $CALLS)"
eq "$(printf '%s\n' "$ERR" | tail -n1)" "gc-helm: open: tk-pred names tk-succ in rig gc-toolkit now, not tk-pred (--if-subject). No conversation filed." \
  "(IF-SUBJECT) …its last line naming where the reference leads now and the subject shown"
FAKE_PR_ROWS='[]'; run_resolve tk-pred --if-subject tk-succ
eq "$RC" "0" "(IF-SUBJECT) --if-subject naming the successor the reference leads to files"
grep -q -- '--deps tracks:tk-succ' <<< "$CALLS" \
  && ok "(IF-SUBJECT) …on the successor" || bad "(IF-SUBJECT) filed on the successor (calls: $CALLS)"
FAKE_PR_ROWS='[]'; run_resolve tk-live1 --if-subject=tk-live1
eq "$RC" "0" "(IF-SUBJECT) a live bead that is the subject shown files"
grep -q -- '--deps tracks:tk-live1' <<< "$CALLS" \
  && ok "(IF-SUBJECT) …on it" || bad "(IF-SUBJECT) filed on the live bead (calls: $CALLS)"

# (RESOLVE-CHAIN) a multi-hop chain (head -> mid -> succ) resolves to the end.
FAKE_PR_ROWS='[]'; run_resolve tk-head
eq "$RC" "0" "(RESOLVE-CHAIN) a supersede chain resolves and files"
grep -q -- '--deps tracks:tk-succ' <<< "$CALLS" \
  && ok "(RESOLVE-CHAIN) followed head->mid->succ to the live end" \
  || bad "(RESOLVE-CHAIN) chain not followed to the end (calls: $CALLS)"

# (RESOLVE-LIVE) a live bead id passes through unchanged and unremarked.
FAKE_PR_ROWS='[]'; run_resolve tk-live1
eq "$RC" "0" "(RESOLVE-LIVE) a live bead id still files"
grep -q -- '--deps tracks:tk-live1' <<< "$CALLS" \
  && ok "(RESOLVE-LIVE) filed on the id as given" || bad "(RESOLVE-LIVE) filed elsewhere (calls: $CALLS)"
grep -qiE 'superseded|PR #' <<< "$ERR" \
  && bad "(RESOLVE-LIVE) a live id must not trigger a redirect note (err: $ERR)" \
  || ok "(RESOLVE-LIVE) no redirect note for a live id"

# (RESOLVE-CYCLE) a superseded-by cycle is refused, not guessed; nothing filed.
FAKE_PR_ROWS='[]'; run_resolve tk-cyc1
eq "$RC" "4" "(RESOLVE-CYCLE) a supersede cycle exits 4"
[ -z "$CALLS" ] && ok "(RESOLVE-CYCLE) nothing filed on a cycle" || bad "(RESOLVE-CYCLE) filed despite a cycle (calls: $CALLS)"
grep -q 'cycle' <<< "$ERR" && ok "(RESOLVE-CYCLE) names the cycle" || bad "(RESOLVE-CYCLE) message (err: $ERR)"

# (RESOLVE-BROKEN-POINTER) a superseded id whose successor does not resolve is
# refused — never a silent fall-back to opening the settled predecessor.
FAKE_PR_ROWS='[]'; run_resolve tk-pred2
eq "$RC" "4" "(RESOLVE-BROKEN-POINTER) an unresolvable successor exits 4"
[ -z "$CALLS" ] \
  && ok "(RESOLVE-BROKEN-POINTER) nothing filed on the settled predecessor" \
  || bad "(RESOLVE-BROKEN-POINTER) filed something (calls: $CALLS)"
grep -q 'tk-gone' <<< "$ERR" \
  && ok "(RESOLVE-BROKEN-POINTER) names the successor it could not resolve" \
  || bad "(RESOLVE-BROKEN-POINTER) names the successor (err: $ERR)"

# (RESOLVE-GATE) a closed gate, an infrastructure bead and a template name their
# successor as any bead does, though a plain listing hides each of them.
for _hidden in tk-oldgate tk-oldinfra tk-oldtmpl; do
  set +e
  OUT="$(PATH="$TMP/resbin:$PATH" sh "$SCRIPT" resolve "$_hidden" 2>"$TMP/err")"; RC=$?
  set -e
  eq "$RC/$OUT" "0/tk-succ" "(RESOLVE-GATE) superseded $_hidden resolves to its successor"
done

# (RESOLVE-SETTLED) a closed bead whose read answers and names no successor is
# itself the answer.
set +e
OUT="$(PATH="$TMP/resbin:$PATH" sh "$SCRIPT" resolve tk-settled 2>"$TMP/err")"; RC=$?
set -e
eq "$RC/$OUT" "0/tk-settled" "(RESOLVE-SETTLED) a closed bead that names no successor resolves to itself"

# (RESOLVE-UNREAD) a closed bead whose list row does not read is refused: a failed
# read, output that is not JSON, an answer that is no listing and a listing without
# the row each say nothing about its successor, and none of them is "it names none".
for _unread in tk-listfail tk-listjunk tk-listerr tk-listgone; do
  set +e
  OUT="$(PATH="$TMP/resbin:$PATH" sh "$SCRIPT" resolve "$_unread" 2>"$TMP/err")"; RC=$?
  set -e
  eq "$RC/$OUT" "4/" "(RESOLVE-UNREAD) resolve refuses $_unread, and prints no id"
  grep -q "$_unread is closed, and its list row did not read" "$TMP/err" \
    && ok "(RESOLVE-UNREAD) the refusal says why, for $_unread" \
    || bad "(RESOLVE-UNREAD) the refusal says why, for $_unread (err: $(cat "$TMP/err"))"
  FAKE_PR_ROWS='[]'; run_resolve "$_unread"
  eq "$RC" "4" "(RESOLVE-UNREAD) open refuses $_unread"
  [ -z "$CALLS" ] && ok "(RESOLVE-UNREAD) nothing filed on $_unread" || bad "(RESOLVE-UNREAD) filed on $_unread (calls: $CALLS)"
done

# (RESOLVE-PR-NUMBER) a bare PR number resolves to the anchor recording it.
FAKE_PR_ROWS='[{"id":"tk-prbead","status":"open","metadata":{"pr_number":"615","pr_url":"https://github.com/o/r/pull/615"}}]'
run_resolve 615
eq "$RC" "0" "(RESOLVE-PR-NUMBER) a PR number resolves and files"
grep -q -- '--deps tracks:tk-prbead' <<< "$CALLS" \
  && ok "(RESOLVE-PR-NUMBER) filed on the bead whose pr_number matches" \
  || bad "(RESOLVE-PR-NUMBER) filed elsewhere (calls: $CALLS)"
grep -q 'PR #615 -> tk-prbead' <<< "$ERR" \
  && ok "(RESOLVE-PR-NUMBER) says which bead it matched" || bad "(RESOLVE-PR-NUMBER) match not announced (err: $ERR)"
run_resolve 615 --if-subject tk-prbead2
eq "$RC" "4" "(IF-SUBJECT-PR) a PR whose anchor is another bead than the one shown exits 4"
[ -z "$CALLS" ] && ok "(IF-SUBJECT-PR) …filing nothing" || bad "(IF-SUBJECT-PR) filed something (calls: $CALLS)"

# (RESOLVE-PR-URL) a PR URL resolves the same way, pinning the repo.
FAKE_PR_ROWS='[{"id":"tk-prbead","status":"open","metadata":{"pr_number":"615","pr_url":"https://github.com/o/r/pull/615"}}]'
run_resolve 'https://github.com/o/r/pull/615'
eq "$RC" "0" "(RESOLVE-PR-URL) a PR URL resolves and files"
grep -q -- '--deps tracks:tk-prbead' <<< "$CALLS" \
  && ok "(RESOLVE-PR-URL) filed on the anchor whose pr_url matches" || bad "(RESOLVE-PR-URL) filed elsewhere (calls: $CALLS)"

# (RESOLVE-PR-URL-DISAMBIG) two beads share a number; the URL pins the repo.
FAKE_PR_ROWS='[{"id":"tk-prbead","status":"open","metadata":{"pr_number":"615","pr_url":"https://github.com/o/r1/pull/615"}},{"id":"tk-prbead2","status":"open","metadata":{"pr_number":"615","pr_url":"https://github.com/o/r2/pull/615"}}]'
run_resolve 'https://github.com/o/r1/pull/615'
eq "$RC" "0" "(RESOLVE-PR-URL-DISAMBIG) the URL disambiguates a shared number"
grep -q -- '--deps tracks:tk-prbead' <<< "$CALLS" \
  && ok "(RESOLVE-PR-URL-DISAMBIG) the repo in the URL selects one bead" \
  || bad "(RESOLVE-PR-URL-DISAMBIG) filed elsewhere (calls: $CALLS)"

# (RESOLVE-PR-URL-SUBPAGE) a browser URL from a PR subpage (…/pull/615/files)
# resolves the same anchor: the stored pr_url is the canonical …/pull/<number>,
# so the paste is canonicalized before the comparison.
FAKE_PR_ROWS='[{"id":"tk-prbead","status":"open","metadata":{"pr_number":"615","pr_url":"https://github.com/o/r/pull/615"}}]'
run_resolve 'https://github.com/o/r/pull/615/files'
eq "$RC" "0" "(RESOLVE-PR-URL-SUBPAGE) a PR subpage URL resolves and files"
grep -q -- '--deps tracks:tk-prbead' <<< "$CALLS" \
  && ok "(RESOLVE-PR-URL-SUBPAGE) filed on the anchor whose canonical pr_url matches" \
  || bad "(RESOLVE-PR-URL-SUBPAGE) filed elsewhere (calls: $CALLS)"

# (RESOLVE-PR-URL-QUERY) a URL carrying a query string (…/pull/615?diff=split)
# resolves the same anchor for the same reason.
FAKE_PR_ROWS='[{"id":"tk-prbead","status":"open","metadata":{"pr_number":"615","pr_url":"https://github.com/o/r/pull/615"}}]'
run_resolve 'https://github.com/o/r/pull/615?diff=split'
eq "$RC" "0" "(RESOLVE-PR-URL-QUERY) a PR URL with a query string resolves and files"
grep -q -- '--deps tracks:tk-prbead' <<< "$CALLS" \
  && ok "(RESOLVE-PR-URL-QUERY) filed on the anchor whose canonical pr_url matches" \
  || bad "(RESOLVE-PR-URL-QUERY) filed elsewhere (calls: $CALLS)"

# (RESOLVE-PR-URL-SUBPAGE-DISAMBIG) canonicalizing the paste keeps the repo, so
# a subpage URL still pins one bead among a shared number.
FAKE_PR_ROWS='[{"id":"tk-prbead","status":"open","metadata":{"pr_number":"615","pr_url":"https://github.com/o/r1/pull/615"}},{"id":"tk-prbead2","status":"open","metadata":{"pr_number":"615","pr_url":"https://github.com/o/r2/pull/615"}}]'
run_resolve 'https://github.com/o/r1/pull/615/files'
eq "$RC" "0" "(RESOLVE-PR-URL-SUBPAGE-DISAMBIG) a subpage URL disambiguates a shared number"
grep -q -- '--deps tracks:tk-prbead' <<< "$CALLS" \
  && ok "(RESOLVE-PR-URL-SUBPAGE-DISAMBIG) the repo in the subpage URL selects one bead" \
  || bad "(RESOLVE-PR-URL-SUBPAGE-DISAMBIG) filed elsewhere (calls: $CALLS)"

# (RESOLVE-PR-MISSING) a PR no bead records fails closed, nothing filed.
FAKE_PR_ROWS='[]'; run_resolve 999
eq "$RC" "4" "(RESOLVE-PR-MISSING) an unrecorded PR exits 4"
[ -z "$CALLS" ] && ok "(RESOLVE-PR-MISSING) nothing filed" || bad "(RESOLVE-PR-MISSING) filed something (calls: $CALLS)"
grep -q 'no open bead records PR #999' <<< "$ERR" \
  && ok "(RESOLVE-PR-MISSING) names the PR it could not resolve" || bad "(RESOLVE-PR-MISSING) message (err: $ERR)"

# (RESOLVE-PR-AMBIGUOUS) a bare number several beads record is refused by name.
FAKE_PR_ROWS='[{"id":"tk-prbead","status":"open","metadata":{"pr_number":"615"}},{"id":"tk-prbead2","status":"open","metadata":{"pr_number":"615"}}]'
run_resolve 615
eq "$RC" "4" "(RESOLVE-PR-AMBIGUOUS) an ambiguous PR number exits 4"
[ -z "$CALLS" ] && ok "(RESOLVE-PR-AMBIGUOUS) nothing filed" || bad "(RESOLVE-PR-AMBIGUOUS) filed something (calls: $CALLS)"
grep -q 'ambiguous' <<< "$ERR" && ok "(RESOLVE-PR-AMBIGUOUS) says ambiguous" || bad "(RESOLVE-PR-AMBIGUOUS) message (err: $ERR)"
grep -q 'tk-prbead2' <<< "$ERR" && ok "(RESOLVE-PR-AMBIGUOUS) names every candidate" || bad "(RESOLVE-PR-AMBIGUOUS) names candidates (err: $ERR)"

# (RESOLVE-PR-REWORK) a rework records its anchor's PR too, and names the anchor
# in anchor_bead, so the PR resolves to the anchor by number and by URL rather
# than reading as two candidates. The live rows record pr_number both as a JSON
# number and as a string, so the anchor and the rework here differ the same way.
FAKE_PR_ROWS='[{"id":"tk-prbead","status":"open","metadata":{"merge_result":"pull_request","pr_number":615,"pr_url":"https://github.com/o/r/pull/615"}},{"id":"tk-rework","status":"open","metadata":{"task_kind":"rework","anchor_bead":"tk-prbead","pr_number":"615","pr_url":"https://github.com/o/r/pull/615"}}]'
for REF in 615 'https://github.com/o/r/pull/615'; do
    run_resolve "$REF"
    eq "$RC" "0" "(RESOLVE-PR-REWORK) $REF, recorded by an anchor and its rework, resolves and files"
    grep -q -- '--deps tracks:tk-prbead' <<< "$CALLS" \
      && ok "(RESOLVE-PR-REWORK) $REF files on the anchor" \
      || bad "(RESOLVE-PR-REWORK) $REF filed elsewhere (calls: $CALLS)"
    grep -q -- '--deps tracks:tk-rework' <<< "$CALLS" \
      && bad "(RESOLVE-PR-REWORK) $REF filed on the rework" \
      || ok "(RESOLVE-PR-REWORK) $REF never files on the rework"
    grep -q 'PR #615 -> tk-prbead' <<< "$ERR" \
      && ok "(RESOLVE-PR-REWORK) $REF says which anchor it matched" \
      || bad "(RESOLVE-PR-REWORK) $REF match not announced (err: $ERR)"
done

# (RESOLVE-PR-REWORK-REPOS) two anchors in different repos share #615, and each
# has a rework recording it. The bare number names the two anchors and refuses;
# the URL pins one repo and resolves to that repo's anchor.
FAKE_PR_ROWS='[{"id":"tk-prbead","status":"open","metadata":{"pr_number":"615","pr_url":"https://github.com/o/r1/pull/615"}},{"id":"tk-rework","status":"open","metadata":{"anchor_bead":"tk-prbead","pr_number":"615","pr_url":"https://github.com/o/r1/pull/615"}},{"id":"tk-prbead2","status":"open","metadata":{"pr_number":"615","pr_url":"https://github.com/o/r2/pull/615"}},{"id":"tk-rework2","status":"open","metadata":{"anchor_bead":"tk-prbead2","pr_number":"615","pr_url":"https://github.com/o/r2/pull/615"}}]'
run_resolve 615
eq "$RC" "4" "(RESOLVE-PR-REWORK-REPOS) a bare number two anchors share exits 4"
[ -z "$CALLS" ] && ok "(RESOLVE-PR-REWORK-REPOS) nothing filed" || bad "(RESOLVE-PR-REWORK-REPOS) filed something (calls: $CALLS)"
grep -q 'ambiguous' <<< "$ERR" && grep -qw 'tk-prbead' <<< "$ERR" && grep -qw 'tk-prbead2' <<< "$ERR" \
  && ok "(RESOLVE-PR-REWORK-REPOS) names both anchors as ambiguous" \
  || bad "(RESOLVE-PR-REWORK-REPOS) message (err: $ERR)"
grep -q 'tk-rework' <<< "$ERR" \
  && bad "(RESOLVE-PR-REWORK-REPOS) a rework is named as a candidate of its own (err: $ERR)" \
  || ok "(RESOLVE-PR-REWORK-REPOS) no rework is a candidate of its own"
run_resolve 'https://github.com/o/r2/pull/615'
eq "$RC" "0" "(RESOLVE-PR-REWORK-REPOS) the URL resolves the shared number"
grep -q -- '--deps tracks:tk-prbead2' <<< "$CALLS" \
  && ok "(RESOLVE-PR-REWORK-REPOS) the URL files on its repo's anchor" \
  || bad "(RESOLVE-PR-REWORK-REPOS) filed elsewhere (calls: $CALLS)"

# (RESOLVE-PR-REWORK-ORPHAN) a live rework whose anchor_bead names no live bead
# refuses, naming both, and never files on the rework in the anchor's place.
FAKE_PR_ROWS='[{"id":"tk-rework","status":"open","metadata":{"anchor_bead":"tk-gone","pr_number":"615","pr_url":"https://github.com/o/r/pull/615"}}]'
run_resolve 615
eq "$RC" "4" "(RESOLVE-PR-REWORK-ORPHAN) a rework of an anchor that is not live exits 4"
[ -z "$CALLS" ] && ok "(RESOLVE-PR-REWORK-ORPHAN) nothing filed" || bad "(RESOLVE-PR-REWORK-ORPHAN) filed something (calls: $CALLS)"
grep -q 'tk-rework' <<< "$ERR" && grep -q 'tk-gone' <<< "$ERR" \
  && ok "(RESOLVE-PR-REWORK-ORPHAN) names the rework and its anchor" \
  || bad "(RESOLVE-PR-REWORK-ORPHAN) message (err: $ERR)"

# (RESOLVE-PR-DEFERRED) a PR whose anchor sits in a NON-OPEN live state (deferred)
# resolves too. The resolver's status set must be the pack's live set
# (open,in_progress,blocked,deferred,hooked,pinned), bd-lib.sh's
# _BD_ANCHOR_STATUSES less closed. FAKE_DEFERRED_ROWS is
# visible only to a query carrying `deferred`, so a resolver searching
# open,in_progress,blocked alone finds nothing here and exits 4.
FAKE_PR_ROWS='[]'
export FAKE_DEFERRED_ROWS='[{"id":"tk-defbead","status":"deferred","metadata":{"pr_number":"616","pr_url":"https://github.com/o/r/pull/616"}}]'
run_resolve 616
eq "$RC" "0" "(RESOLVE-PR-DEFERRED) a PR anchor in a non-open live state resolves and files"
grep -q -- '--deps tracks:tk-defbead' <<< "$CALLS" \
  && ok "(RESOLVE-PR-DEFERRED) filed on the deferred anchor recording the PR" \
  || bad "(RESOLVE-PR-DEFERRED) not filed on the deferred anchor (calls: $CALLS)"
grep -q 'PR #616 -> tk-defbead' <<< "$ERR" \
  && ok "(RESOLVE-PR-DEFERRED) says which bead it matched" || bad "(RESOLVE-PR-DEFERRED) match not announced (err: $ERR)"
unset FAKE_PR_ROWS FAKE_DEFERRED_ROWS

# --- (RESOLVE-PR-UNREADABLE) a store that will not read fails the number CLOSED -
# A bare PR number is unique only across EVERY live store, so the search must be
# able to read them all: a per-rig `gc bd list` that errors, or answers with a
# non-array payload, leaves the candidate set incomplete and the resolution is
# refused rather than resolved from the stores that answered — otherwise a number
# an unreadable store also records would open a conversation on the wrong anchor. Two
# rig stores: rigA does not read, rigB records PR #615. Driven over `open` so
# "nothing filed" is observable, with a readable-but-EMPTY control proving the
# refusal keys on unreadability, not merely on a second rig existing.
mkdir -p "$TMP/unread/rigA/.beads" "$TMP/unread/rigB/.beads" "$TMP/unread/bin"
{ printf '#!%s\n' "${BASH:-/usr/bin/env bash}"; cat; } > "$TMP/unread/bin/gc" <<UNREADGC
# rigA (prefix aa) is scanned first; its ledger read is controlled by \$RIGA_MODE:
# fail = non-zero exit, badshape = rc 0 with a non-array answer, ok = \$RIGA_ROWS,
# an empty array unless a case sets it (readable, no PR rows). rigB (prefix tk)
# records PR #615. The PR search
# carries the --db of the rig it scans, so the arms tell the ledgers apart by path.
case "\$1 \${2:-}" in
  "rig list")
    jq -n '{rigs:[{name:"riga",path:"$TMP/unread/rigA",prefix:"aa"},{name:"rigb",path:"$TMP/unread/rigB",prefix:"tk"}]}' ;;
  "bd list")
    case "\$*" in
      *"$TMP/unread/rigA/.beads"*)
        case "\${RIGA_MODE:-fail}" in
          badshape) printf '{"error":"dolt is wedged"}\n' ;;
          ok)       printf '%s\n' "\${RIGA_ROWS:-[]}" ;;
          *)        echo "dolt: connection refused" >&2; exit 7 ;;
        esac ;;
      *"$TMP/unread/rigB/.beads"*) printf '%s' "\${FAKE_PR_ROWS:-[]}" ;;
      *) printf '[]' ;;
    esac ;;
  "bd show")
    # Reached only if the resolver does NOT refuse an unreadable store: it would
    # then resolve #615 from rigB and file a conversation, so this arm lets that path
    # complete (RC 0, a non-empty CALLS) and the assertions below catch it.
    case "\$3" in
      tk-prbead) jq -n '[{id:"tk-prbead",status:"open",title:"the PR anchor"}]' ;;
      *)         printf '{"error":"no issues found"}\n'; exit 1 ;;
    esac ;;
  "bd create") printf 'bd create %s\n' "\$*" >> "\$FAKE_CALLS"; jq -n '{id:"tk-convU"}' ;;
  "bd update") printf 'bd update %s\n' "\$*" >> "\$FAKE_CALLS" ;;
esac
exit 0
UNREADGC
chmod +x "$TMP/unread/bin/gc"
export FAKE_PR_ROWS='[{"id":"tk-prbead","status":"open","metadata":{"pr_number":"615","pr_url":"https://github.com/o/r/pull/615"}}]'

run_unread() { # <riga-mode> <verb> -> RC/OUT/ERR/CALLS
    : > "$FAKE_CALLS"
    set +e
    OUT="$(RIGA_MODE="$1" PATH="$TMP/unread/bin:$PATH" sh "$SCRIPT" "$2" 615 2>"$TMP/err")"; RC=$?
    set -e
    ERR="$(cat "$TMP/err")"; CALLS="$(cat "$FAKE_CALLS")"
}

# rigA's read fails (non-zero): refuse, name the ledger, file nothing.
run_unread fail open
eq "$RC" "4" "(RESOLVE-PR-UNREADABLE) a non-zero per-rig read fails the resolution closed"
[ -z "$CALLS" ] && ok "(RESOLVE-PR-UNREADABLE) nothing filed when a store errored" \
  || bad "(RESOLVE-PR-UNREADABLE) filed despite an unreadable store (calls: $CALLS)"
grep -q 'riga' <<< "$ERR" && ok "(RESOLVE-PR-UNREADABLE) names the ledger that made the proof incomplete" \
  || bad "(RESOLVE-PR-UNREADABLE) does not name the unreadable ledger (err: $ERR)"

# rigA answers rc 0 but with a non-array payload: same refusal.
run_unread badshape open
eq "$RC" "4" "(RESOLVE-PR-BADSHAPE) a non-array per-rig answer fails the resolution closed"
[ -z "$CALLS" ] && ok "(RESOLVE-PR-BADSHAPE) nothing filed on a non-array answer" \
  || bad "(RESOLVE-PR-BADSHAPE) filed despite a non-array answer (calls: $CALLS)"
grep -q 'riga' <<< "$ERR" && ok "(RESOLVE-PR-BADSHAPE) names the unreadable ledger" \
  || bad "(RESOLVE-PR-BADSHAPE) does not name the ledger (err: $ERR)"

# CONTROL: rigA is readable but empty, so the scan finds #615 in rigB and
# resolves — proving the refusal keys on unreadability, not on a second store.
run_unread ok resolve
eq "$OUT" "tk-prbead" "(RESOLVE-PR-UNREADABLE-CONTROL) a readable empty store does not block resolution"
grep -q 'PR #615 -> tk-prbead' <<< "$ERR" \
  && ok "(RESOLVE-PR-UNREADABLE-CONTROL) announces the match found in the readable store" \
  || bad "(RESOLVE-PR-UNREADABLE-CONTROL) match not announced (err: $ERR)"

# (RESOLVE-PR-REWORK-CROSS-STORE) the anchor a rework names is proved live
# against every store the search read, not only the rework's own: rigA, read
# first, holds the anchor, and rigB holds the rework, both recording #615.
export RIGA_ROWS='[{"id":"aa-anchor","status":"open","metadata":{"pr_number":"615"}}]'
FAKE_PR_ROWS='[{"id":"tk-rework","status":"open","metadata":{"anchor_bead":"aa-anchor","pr_number":"615"}}]'
run_unread ok resolve
eq "$RC $OUT" "0 aa-anchor" "(RESOLVE-PR-REWORK-CROSS-STORE) a rework resolves to its live anchor in another store"
unset RIGA_ROWS FAKE_PR_ROWS

# --- (RESOLVE-PR-NO-LEDGER) a listed rig with no .beads store fails CLOSED ------
# Distinct from the non-zero-exit and non-array reads above: here the ledger is
# simply absent, so it cannot be pinned with --db and the per-rig read would fall
# back to the session default store — one store read twice, this rig never read.
# That leaves the cross-store uniqueness proof silently incomplete, and a number
# the unread rig also records could open a conversation on the wrong anchor. rigA has no
# .beads dir and is scanned first; rigB records #615 but is never reached.
mkdir -p "$TMP/noledger/rigA" "$TMP/noledger/rigB/.beads" "$TMP/noledger/bin"
{ printf '#!%s\n' "${BASH:-/usr/bin/env bash}"; cat; } > "$TMP/noledger/bin/gc" <<NOLEDGERGC
case "\$1 \${2:-}" in
  "rig list")
    jq -n '{rigs:[{name:"riga",path:"$TMP/noledger/rigA",prefix:"aa"},{name:"rigb",path:"$TMP/noledger/rigB",prefix:"tk"}]}' ;;
  "bd list")
    case "\$*" in
      *"$TMP/noledger/rigB/.beads"*) printf '%s' "\${FAKE_PR_ROWS:-[]}" ;;
      *) printf '[]' ;;
    esac ;;
  "bd show")
    case "\$3" in
      tk-prbead) jq -n '[{id:"tk-prbead",status:"open",title:"the PR anchor"}]' ;;
      *)         printf '{"error":"no issues found"}\n'; exit 1 ;;
    esac ;;
  "bd create") printf 'bd create %s\n' "\$*" >> "\$FAKE_CALLS"; jq -n '{id:"tk-convN"}' ;;
  "bd update") printf 'bd update %s\n' "\$*" >> "\$FAKE_CALLS" ;;
esac
exit 0
NOLEDGERGC
chmod +x "$TMP/noledger/bin/gc"
export FAKE_PR_ROWS='[{"id":"tk-prbead","status":"open","metadata":{"pr_number":"615","pr_url":"https://github.com/o/r/pull/615"}}]'
: > "$FAKE_CALLS"
set +e
OUT="$(PATH="$TMP/noledger/bin:$PATH" sh "$SCRIPT" open 615 2>"$TMP/err")"; RC=$?
set -e
ERR="$(cat "$TMP/err")"; CALLS="$(cat "$FAKE_CALLS")"
eq "$RC" "4" "(RESOLVE-PR-NO-LEDGER) a rig with no .beads store fails the resolution closed"
[ -z "$CALLS" ] && ok "(RESOLVE-PR-NO-LEDGER) nothing filed when a rig ledger is missing" \
  || bad "(RESOLVE-PR-NO-LEDGER) filed despite a missing ledger (calls: $CALLS)"
grep -q 'riga' <<< "$ERR" && ok "(RESOLVE-PR-NO-LEDGER) names the rig whose ledger is missing" \
  || bad "(RESOLVE-PR-NO-LEDGER) does not name the missing ledger (err: $ERR)"
unset FAKE_PR_ROWS

# --- (RESOLVE-ENGAGE) the resolved subject drives the write ------------------
# engage resolves the same reference open does, then holds a conversation about
# the LIVE bead in a new sitting. These cases drive the REAL verb over a stub
# that answers the resolve reads, the conversation lookup, the spawn and the
# bind, and assert the id it writes is the RESOLVED one (a supersede chain's
# successor, or the bead a PR number records), never the reference typed.
mkdir -p "$TMP/rebin"
{ printf '#!%s\n' "${BASH:-/usr/bin/env bash}"; cat; } > "$TMP/rebin/gc" <<'REBIN'
# `bd show` branches on the id so a supersede chain and a live bead read
# differently. The conversation tk-convE tracks $FAKE_CONV_SUBJ, waiting in the
# queue until a bind writes the assignee kept in $CONV_STATE. `bd list` tells
# the PR search (carries `blocked` in --status) apart from a by-id read, which
# answers tk-convE's own row with its edges. The
# session list holds no sitting; `session new` returns a fixed identity, its
# alias qualified as gascity stores it. Mutations append to $FAKE_CALLS.
case "$1 ${2:-}" in
  "rig list")
    jq -n '{rigs:[{name:"gc-toolkit", path:env.REBINRIG, prefix:"tk"}]}' ;;
  "bd show")
    case "$3" in
      tk-pred)   jq -n '[{id:"tk-pred",   status:"closed", metadata:{}, dependencies:[{id:"tk-succ", dependency_type:"supersedes"}]}]' ;;
      tk-succ)   jq -n '[{id:"tk-succ",   status:"open",   title:"the live successor"}]' ;;
      tk-prbead) jq -n '[{id:"tk-prbead", status:"open",   title:"the PR anchor"}]' ;;
      tk-convE)
        _a="$(cat "$CONV_STATE" 2>/dev/null || true)"
        jq -n --arg a "${_a:-human}" --arg s "${FAKE_CONV_SUBJ:-}" '[{id:"tk-convE", issue_type:"task", status:"open", assignee:$a, title:"an earlier concern", dependencies:[{id:$s, dependency_type:"tracks"}]}]' ;;
      *) printf '{"error":"no issues found"}\n'; exit 1 ;;
    esac ;;
  "bd list")
    _id=""; _p=""
    for a in "$@"; do [ "$_p" = "--id" ] && _id="$a"; _p="$a"; done
    case "$*" in
      *blocked*) printf '%s' "${FAKE_PR_ROWS:-[]}" ;;
      *)
        if [ "$_id" = tk-convE ]; then
          _a="$(cat "$CONV_STATE" 2>/dev/null || true)"
          jq -n --arg a "${_a:-human}" --arg s "${FAKE_CONV_SUBJ:-}" '[{id:"tk-convE", issue_type:"task", status:"open", assignee:$a, title:"an earlier concern", created_at:"2026-10-01T00:00:00Z", dependencies:[{issue_id:"tk-convE", depends_on_id:$s, type:"tracks"}]}]'
        elif [ "$_id" = tk-pred ]; then
          jq -n '[{id:"tk-pred", status:"closed", dependencies:[{issue_id:"tk-pred", depends_on_id:"tk-succ", type:"supersedes"}]}]'
        else printf '[]'; fi ;;
    esac ;;
  "bd dep")
    case "$3" in
      list)
        if [ "$4" = "${FAKE_CONV_SUBJ:-}" ] && [ -n "$4" ] && case " $* " in *" --type tracks "*) true ;; *) false ;; esac; then
          _a="$(cat "$CONV_STATE" 2>/dev/null || true)"
          jq -n --arg a "${_a:-human}" '[{id:"tk-convE", issue_type:"task", status:"open", assignee:$a, title:"an earlier concern", created_at:"2026-10-01T00:00:00Z", dependency_type:"tracks"}]'
        else printf '[]\n'; fi ;;
      *) printf 'bd dep %s\n' "$*" >> "$FAKE_CALLS" ;;
    esac ;;
  "bd update")
    printf 'bd update %s\n' "$*" >> "$FAKE_CALLS"
    _sn="$(printf '%s' "$*" | sed -n 's/.* --assignee \([^ ]*\).*$/\1/p')"
    [ -n "$_sn" ] && printf '%s' "$_sn" > "$CONV_STATE" ;;
  "session list")
    jq -n '{sessions:[]}' ;;
  "session new")
    jq -n '{session_id:"hq-fake", session_name:"s-hq-fake", alias:"gc-toolkit/gc-toolkit.tk-convE"}' ;;
esac
exit 0
REBIN
chmod +x "$TMP/rebin/gc"
# A real .beads store for the rig, so the resolver can pin --db for the PR search
# engage runs; without it the resolver fails closed before resolving. engage
# also refuses up front a rig whose checkout carries no converse template
# (agents/converse-*), so the fixture carries one; without it engage exits 4
# before it resolves and binds.
mkdir -p "$TMP/rebinrig/.beads" "$TMP/rebinrig/agents/converse-claude-opus"
export REBINRIG="$TMP/rebinrig"
export CONV_STATE="$TMP/conv_state"

# run_engage <arg> — drive the REAL cmd_engage through the spawn/bind path,
# --no-attach so no session is attached; CONV_STATE reset so the pre-bind read
# sees the conversation waiting in the queue.
run_engage() {
    : > "$FAKE_CALLS"; : > "$CONV_STATE"
    set +e
    OUT="$(PATH="$TMP/rebin:$PATH" sh "$SCRIPT" engage "$1" --no-input --no-attach 2>"$TMP/err")"; RC=$?
    set -e
    ERR="$(cat "$TMP/err")"; CALLS="$(cat "$FAKE_CALLS")"
}

# (RESOLVE-ENGAGE-SUPERSEDE) engage holds the successor's conversation.
export FAKE_PR_ROWS='[]' FAKE_CONV_SUBJ=tk-succ
run_engage tk-pred
eq "$RC" "0" "(RESOLVE-ENGAGE-SUPERSEDE) engage resolves a settled id and binds a sitting"
grep -q 'conversation tk-convE for tk-succ' <<< "$OUT" \
  && ok "(RESOLVE-ENGAGE-SUPERSEDE) the sitting holds the live successor's conversation" \
  || bad "(RESOLVE-ENGAGE-SUPERSEDE) sitting is on the successor (out: $OUT err: $ERR)"
grep -q 'tk-pred is closed and superseded' <<< "$ERR" \
  && ok "(RESOLVE-ENGAGE-SUPERSEDE) announces the redirect before spawning" \
  || bad "(RESOLVE-ENGAGE-SUPERSEDE) redirect announced (err: $ERR)"
grep -q 'bd update tk-convE --if-assignee human --if-status open --unset-metadata gc.session_id --unset-metadata gc.session_name --assignee gc-toolkit/gc-toolkit.tk-convE' <<< "$CALLS" \
  && ok "(RESOLVE-ENGAGE-SUPERSEDE) binds the conversation to the sitting's alias, guarded on the queue and open" \
  || bad "(RESOLVE-ENGAGE-SUPERSEDE) bound the resolved bead's conversation (calls: $CALLS)"

# (RESOLVE-ENGAGE-PR) engage holds the conversation about the PR's bead.
export FAKE_PR_ROWS='[{"id":"tk-prbead","status":"open","metadata":{"pr_number":"615","pr_url":"https://github.com/o/r/pull/615"}}]' FAKE_CONV_SUBJ=tk-prbead
run_engage 615
eq "$RC" "0" "(RESOLVE-ENGAGE-PR) engage resolves a PR number and binds a sitting"
grep -q 'conversation tk-convE for tk-prbead' <<< "$OUT" \
  && ok "(RESOLVE-ENGAGE-PR) the sitting holds the conversation on the bead recording the PR" \
  || bad "(RESOLVE-ENGAGE-PR) sitting is on the PR anchor (out: $OUT err: $ERR)"
grep -q 'PR #615 -> tk-prbead' <<< "$ERR" \
  && ok "(RESOLVE-ENGAGE-PR) announces the PR match before spawning" \
  || bad "(RESOLVE-ENGAGE-PR) PR match announced (err: $ERR)"
unset FAKE_PR_ROWS CONV_STATE FAKE_CONV_SUBJ

# --- (SYNTAX) the shipped script still parses ---------------------------------
sh -n "$SCRIPT" 2>/dev/null && ok "(SYNTAX) gc-helm.sh parses as POSIX sh" || bad "(SYNTAX) sh -n failed"

echo ""
echo "gc-helm open: $PASS passed, $FAIL failed"
[ "$FAIL" -eq 0 ] || exit 1
