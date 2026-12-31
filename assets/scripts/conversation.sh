#!/usr/bin/env bash
# conversation.sh — the shell definition of a conversation's shape
# (specs/tk-0ur8r9p/design.md section 1), the rule the Go one in
# services/gctk/conversation holds for the board and the PR's facts. A
# conversation is an ordinary task that tracks the one bead it is about. It is
# assigned to `human` while it waits in the operator's queue, and to its
# sitting's alias while a sitting holds it. That alias names the task's own id,
# or its `c-` fallback when the runtime refuses the bare id, and a claim records
# it qualified by the session's rig and template binding
# (`<rig>/<binding>.<alias>`), so a held conversation is known by its assignee
# alone, even once its session has closed. Work a person owes is assigned to
# that person and tracks nothing, so the shape tells the two apart. A
# conversation on an open PR holds the PR's merge until it closes, and
# otherwise blocks nothing: the PR's anchor depends on it through a `blocks`
# edge (gc-helm.sh, conversation_hold_merge).
#
# Sourced (never executed). Two forms of the one rule:
#   $CONVERSATION_JQ        jq defs, the in-variable convention (dispatch-path.sh):
#                           prepend them and call
#                             conversation_alias     the assignee is the alias that
#                                                    names the task's own id
#                             conversation_subjects  the beads its tracks edges name
#                             conversation           the whole shape, on a bd list row
#   conversation_assignee   the same assignee rule in shell, for a reader that
#                           holds one bead's fields rather than a listing:
#                             conversation_assignee <assignee> <bead-id>
# conversation.test.sh runs both over one set of assignees, so they cannot
# drift apart.
#
# How the sitting that held a conversation ended:
#   conversation_ending     closed, queue, or nothing while a sitting holds it:
#                             conversation_ending <status> <assignee>
# services/gctk/conversation's Ended is the same rule in Go. conversation.test.sh
# and Ended's test run one table, services/gctk/conversation/testdata/endings.txt,
# so the two cannot drift apart.
#
# A sitting that stays leaves its conversation waiting on one gate of the type
# services/gctk/gate defines as NeedsReview. The gate blocks the conversation,
# its await id names the one piece of work the stay comes back for, and the
# landing order resolves it. The stay's sign-off names it in the
# conversation's `staying:` line (converse-signoff.sh), and the sitting's
# entry reads the stay by it (converse-entry.sh).
#   $STAY_GATE_TYPE         the type, which `gctk gate create --type` takes
#   $STAY_GATE_JQ           jq defs, the same convention:
#                             stay_gate            on a row of a bead the
#                                                  conversation waits on, as
#                                                  `gc bd dep list <conversation>
#                                                  --type blocks --json` prints
#                                                  it: a gate of that type
#                             open_stay_gate       on such a row: one not closed
#                             stay_named           on a conversation's row: the
#                                                  ids its `staying:` lines name
#                             back_unstayed($conv; $at)
#                                                  on such a row, with $conv the
#                                                  conversation's row and $at
#                                                  when its last hand-back was
#                                                  recorded, as `gctk
#                                                  conversation handback`
#                                                  prints it: a gate that
#                                                  closed after that hand-back
#                                                  and that no `staying:` line
#                                                  names, so the work the
#                                                  sitting sent came back
#                                                  before it stayed
# shellcheck disable=SC2034  # read by the scripts that source this file
CONVERSATION_JQ='
  def conversation_alias:
    (.id // "") as $id | ((.assignee // "") | tostring) as $a
    | $id != "" and any(($id, "c-" + $id); . as $n
        | $a == $n or ($a | endswith("/" + $n)) or ($a | endswith("." + $n)));
  def conversation_subjects:
    [ .dependencies[]? | select((.type // "") == "tracks") | (.depends_on_id // empty) ];
  def conversation:
    (.issue_type // "") == "task"
    and ((((.assignee // "") | tostring) == "human") or conversation_alias)
    and (conversation_subjects | length) == 1;
'

STAY_GATE_TYPE="gctk:needs-review"
STAY_GATE_JQ='
  def stay_gate: (.issue_type // "") == "gate" and ((.await_type // "") | tostring) == "'"$STAY_GATE_TYPE"'";
  def open_stay_gate: stay_gate and (((.status // "open") | tostring | ascii_downcase) != "closed");
  def stay_named:
    [ (.notes // "") | tostring | split("\n")[] | select(startswith("staying:"))
      | capture(" \\(waits on (?<w>[^()]*)\\)$") | .w | split(", ")[] | select(. != "") ];
  def back_unstayed($conv; $at):
    stay_gate and (open_stay_gate | not)
    and (((.id // "") | tostring) as $g | ($conv | stay_named) | index($g) == null)
    and (((.closed_at // "") | tostring) > ($at // "" | tostring));
'

# conversation_assignee <assignee> <bead-id> — 0 when <assignee> is one a
# conversation carries: `human`, or the alias that names <bead-id>.
conversation_assignee() {
  local a="${1:-}" id="${2:-}"
  [ -n "$a" ] && [ -n "$id" ] || return 1
  case "$a" in
    human|"$id"|"c-$id"|*/"$id"|*/"c-$id"|*."$id"|*."c-$id") return 0 ;;
  esac
  return 1
}

# conversation_ending <status> <assignee> — how the sitting that held a
# conversation ended, by the conversation's status and assignee: `closed` once
# the conversation closed, and `queue` while it is open and assigned to `human`,
# back in the operator's queue, where a sitting cut short hands it back. It
# prints nothing otherwise, as for a conversation a sitting still holds: in
# progress, or open under its alias while it stays.
conversation_ending() {
  case "${1:-}" in
    closed) echo closed ;;
    open) if [ "${2:-}" = human ]; then echo queue; fi ;;
  esac
}
