#!/usr/bin/env bash
# refinery-requeue.sh — send work the refinery will not land back to the
# polecat pool, through `gc sling` on mol-polecat-work, with the reason the
# resumed worker starts from.
#
#   refinery-requeue.sh --bead <id> --reason <text> [--pool <name>]
#
# The bead is the one this iteration prepared: it must be assigned to this
# refinery ($GC_AGENT), and the refinery's tree for it must hold its branch
# (refinery-lib.sh), so a bead named from a stale variable gets no write. The
# work goes back one of two ways.
#
# A bead that owns an open PR on the record (merge_result=
# pull_request_head_changed) keeps its PR, and its branch has one writer, the
# review run (specs/tk-1tfzr71.108/design.md, section 1), so the work goes to the
# run as an ask (`gctk review ask`) with the reason, in place of a rework child.
# The landing order pours a run only for a record pending at the PR's head,
# never for one open at a changed head, as this record is, so once the ask
# stands the PR is recorded pending at the head the prep read (`gctk pr
# record`), which the run then judges. The ask goes first because its blocks
# edge onto the bead is a wait the evaluator reads: no pass of the landing order
# finds that head pending, with the passed result an earlier run may have left
# there, and nothing asked of it, whenever this run stops. The ask's reason
# opens on a line naming the head, and a requeue of a head whose open ask opens
# on that line files no second ask, as when an earlier run stopped between the
# two writes. An ask that does not land writes nothing else, and the bead stays
# with the refinery for its next patrol, whose find-work takes a bead only asks
# hold. A record that does not land after the ask did leaves the ask holding the
# merge, and files a human gate keyed refinery-requeue-failed on the bead, which
# names the record to write by hand, because a bead an ask blocks is no ready
# work that brings the refinery back to it.
#
# Any other bead, a rework child among them, goes back itself, in five steps
# taken in this order:
#
#   1. A write, guarded on the assignee and status it read, reopens the bead
#      with the rejection_reason, still assigned to this refinery. It clears
#      the claim route (gc.routed_to), and the merge_result and blocked_reason
#      that a park, or a record the landing order found half written, left on
#      it. The arm refuses a bead that is in progress, routed or carrying a
#      merge_result, and the polecat's work gate refuses an open bead that
#      carries a merge_result as finished work. The same write clears the
#      marker a dead publication left (pr_reconcile_pending), since the landing
#      order works a marked bead assigned to nobody as a PR that waits.
#   2. `gctk bead arm` binds the bead to the pool on mol-polecat-work, for the
#      deferred-dispatch order to pour once nothing holds it. The order sends
#      no bead that is assigned.
#   3. A write, guarded on this refinery and open, unassigns the bead and clears
#      its last pour's stamp (gc.execution_routed_to) and the session that last
#      held it, so a run of the landing order that read it before writes
#      nothing (bd's guard).
#   4. `gc sling` pours mol-polecat-work on it. A park on its epic does not
#      hold the pour, as it would hold the arm (docs/steering.md, "In flight").
#      A sling that fails leaves the arm to pour it.
#   5. Once the sling lands, `gctk bead disarm` removes the arm. Left beside
#      the run, the arm would stay as long as anything holds the bead, such as
#      a park on its epic, since the order sends only a bead bd reports ready.
#      A run declined with no gate would then be poured once more, and the arm
#      verb would refuse any other arm on the bead, such as the one a store-only
#      exit makes for its validating closer.
#
# Its branch, target and existing_pr stay, so the rework reuses the PR it may
# have. A cut-off before step 3 leaves the bead assigned to this refinery,
# whose next session takes it again (gctk refinery next) and retries the
# requeue, and the retry's arm finds the one step 2 made and writes nothing. A
# cut-off after step 3 leaves it open, unassigned and armed for the pool. A
# cut-off after step 4, or a disarm that does not land, leaves the arm beside
# the run, as step 5 describes. The first deferred-dispatch pass that finds the
# bead ready while the run is live retires it, because Gas City refuses that
# pass's sling.
#
# An arm that does not land files a human gate keyed refinery-requeue-failed,
# which holds the bead with the refinery until a person clears it, once what
# refused the arm is fixed.
#
# Exit: 0 sent back, or armed to go back, or sent to the review run as an ask
#       1 the work did not go back; the output says why. The bead stays with
#         the refinery, whose next session retries the requeue once a person
#         clears any refinery-requeue-failed gate the run filed
#       2 usage
#       3 the bead left the refinery or changed status after it was read, so
#         the write its guard refused wrote nothing; the output says which
#         write that was. Refused at step 3, the bead keeps its arm, which the
#         deferred-dispatch order does not send while the bead is assigned or
#         not open
set -uo pipefail

PROG="refinery-requeue"
HERE="$(CDPATH='' cd -- "$(dirname -- "${BASH_SOURCE[0]:-$0}")" && pwd)"
# shellcheck source=bd-lib.sh
. "${GC_BD_LIB:-$HERE/bd-lib.sh}" || { echo "$PROG: cannot source bd-lib.sh beside this script" >&2; exit 1; }
# shellcheck source=refinery-lib.sh
. "$HERE/refinery-lib.sh" || { echo "$PROG: cannot source refinery-lib.sh beside this script" >&2; exit 1; }
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin

FORMULA="mol-polecat-work"

usage() { echo "usage: $PROG --bead <id> --reason <text> [--pool <name>]" >&2; exit 2; }
BEAD=""; REASON=""; POOL="polecat"
while [ $# -gt 0 ]; do
  case "$1" in
    --bead|--reason|--pool)
      [ "$#" -ge 2 ] || { echo "$PROG: $1 needs a value" >&2; usage; }
      case "$1" in --bead) BEAD="$2" ;; --reason) REASON="$2" ;; *) POOL="$2" ;; esac
      shift 2 ;;
    -h|--help) sed -n '2,/^set -uo pipefail$/p' "$0" | sed '$d' | sed 's/^# \{0,1\}//'; exit 0 ;;
    *) echo "$PROG: unknown argument '$1'" >&2; usage ;;
  esac
done
[ -n "$BEAD" ] && [ -n "$(printf '%s' "$REASON" | tr -d '[:space:]')" ] || usage

stop() { echo "$PROG: $1; nothing went back to the pool, and $BEAD stays with the refinery" >&2; exit 1; }
# said <refusal> <writer>: a write's refusal on one line, for a gate's message.
said() { printf '%s' "${1:-$2 gave no reason}" | tr -s '[:space:]' ' ' | sed 's/ $//'; }

HOME_DIR=$(refinery_home) || stop "the refinery's own worktree is unknown"
refinery_bead "$BEAD" || stop "$BEAD did not read"
[ -n "${GC_AGENT:-}" ] && [ "$(bead_field assignee)" = "$GC_AGENT" ] \
  || stop "$BEAD is assigned to $(bead_field assignee), not this refinery (${GC_AGENT:-GC_AGENT unset})"
BRANCH=$(bead_meta branch)
refinery_require "$HOME_DIR" "$BEAD" "$BRANCH" || stop "this iteration did not prepare $BEAD"
TARGET=$(bead_meta target)
[ -n "$TARGET" ] || TARGET=$(refinery_default_branch "$HOME_DIR") || TARGET=""
STATUS=$(bead_field status)
ROUTE=$("$HERE/pool-route.sh" "$POOL") || stop "the pool $POOL resolves to no route"

if [ "$(bead_meta merge_result)" = pull_request_head_changed ]; then
  PR=$(bead_meta existing_pr)
  [ -n "$PR" ] || PR=$(bead_meta pr_url)
  [ -n "$PR" ] || stop "$BEAD owns an open PR on the record but names none (existing_pr and pr_url are empty)"
  # The ask goes first and the record second (see the header).
  LINE="The refinery sent $PREP_READ back:"
  ON=$(bd_json list --metadata-field "branch=$BRANCH" --status=open --limit=0) \
    && printf '%s' "$ON" | jq -e 'type == "array"' >/dev/null 2>&1 \
    || stop "the open beads on $BRANCH did not read, so whether an ask for $PREP_READ already stands is unknown"
  ASK=$(printf '%s' "$ON" | jq -r --arg b "$BRANCH" --arg l "$LINE" "$REFINERY_ASK_JQ"'[ .[] | select(refinery_ask($b))
    | select(((.description // "") | split("\n") | .[0]) == $l) ] | sort_by(.created_at // .id) | .[0].id // empty')
  if [ -n "$ASK" ]; then
    echo "$PROG: ask $ASK, which an earlier requeue of $PREP_READ filed, is open on $BRANCH, so no second is filed" >&2
  else
    ARC=0
    AOUT=$("$GCTK" review ask "$BEAD" --reason "$LINE
$REASON" </dev/null 2>&1) || ARC=$?
    [ "$ARC" = 0 ] || stop "the ask that sends $BRANCH to $BEAD's review run did not land ($(said "$AOUT" "gctk review ask")), so $PR is not recorded pending at $PREP_READ"
    ASK=$(printf '%s\n' "$AOUT" | tail -n 1 | cut -d' ' -f1)
    [ -n "$ASK" ] || stop "gctk review ask named no ask on $BEAD, so $PR is not recorded pending at $PREP_READ"
  fi
  RRC=0
  ROUT=$(GC_RIG_ROOT="$HOME_DIR" "$GCTK" pr record "$BEAD" --pr "$PR" --head "$PREP_READ" --target "$TARGET" \
    --refinery "$GC_AGENT" </dev/null 2>&1) || RRC=$?
  case "$RRC" in
    0) ;;
    3) echo "$PROG: $BEAD changed after it was read, so it was left as it is, and ask $ASK holds its merge: $(said "$ROUT" "gctk pr record")" >&2
       exit 3 ;;
    *) HAND="GC_RIG_ROOT=$(printf '%q' "$HOME_DIR") $GCTK pr record $BEAD --pr $PR --head $PREP_READ --target $TARGET --refinery $GC_AGENT"
       "$HERE/human-gate.sh" --subject "$BEAD" --key refinery-requeue-failed --message "The refinery filed ask $ASK to send $BEAD's branch $BRANCH back to its review run ($REASON), but recording $PR as pending at $PREP_READ did not land ($(said "$ROUT" "gctk pr record")). The ask holds the merge, no run takes it until the record names that head, and a bead an ask blocks is no ready work that brings the refinery back. Record it by hand: $HAND, then clear this gate." >/dev/null \
         || echo "$PROG: no refinery-requeue-failed gate landed on $BEAD either; record it by hand: $HAND" >&2
       stop "ask $ASK holds $BEAD's merge, and the record of $PR as pending at $PREP_READ did not land ($(said "$ROUT" "gctk pr record")), so a refinery-requeue-failed gate asks a person to write it" ;;
  esac
  echo "$PROG: $BEAD keeps its PR $PR, recorded pending at $PREP_READ, and the review run the landing order pours takes its ask $ASK: $REASON"
  exit 0
fi

case "$STATUS" in open|in_progress) ;; *) stop "$BEAD is $STATUS, not open or in progress" ;; esac
# bd exits 13 when a guard no longer holds, having written nothing; any other
# failure is the store's, which says nothing about where the bead went.
RC=0
OUT=$(gc bd update "$BEAD" --if-assignee="$GC_AGENT" --if-status="$STATUS" --status=open \
  --set-metadata "rejection_reason=$REASON" --unset-metadata merge_result --unset-metadata blocked_reason \
  --unset-metadata pr_reconcile_pending --unset-metadata gc.routed_to </dev/null 2>&1) || RC=$?
case "$RC" in
  0) ;;
  13) echo "$PROG: $BEAD changed after it was read (no longer $STATUS and assigned to $GC_AGENT), so it was left as it is: $(said "$OUT" "gc bd update")" >&2
      exit 3 ;;
  *) stop "the write that reopens $BEAD exited $RC, a failure of the store rather than a change to $BEAD: $(said "$OUT" "gc bd update")" ;;
esac
ARC=0
AOUT=$("$GCTK" bead arm "$BEAD" --target "$ROUTE" --on "$FORMULA" --reason "refinery requeue: $REASON" </dev/null 2>&1) || ARC=$?
if [ "$ARC" != 0 ]; then
  "$HERE/human-gate.sh" --subject "$BEAD" --key refinery-requeue-failed --message "The refinery is sending $BEAD back to the pool ($REASON), but the arm that binds it to $ROUTE before its release did not land ($(said "$AOUT" "gctk bead arm")). It stays open and assigned to the refinery, and this gate holds it there. Fix what refused the arm, then clear this gate: the refinery's next session takes $BEAD again and sends it back." >/dev/null \
    || echo "$PROG: no refinery-requeue-failed gate landed on $BEAD either, so the refinery's next session retries the requeue" >&2
  stop "the arm that binds $BEAD to $ROUTE did not land ($(said "$AOUT" "gctk bead arm")), so $BEAD was not released"
fi
printf '%s\n' "$AOUT" >&2
RC=0
OUT=$(gc bd update "$BEAD" --if-assignee="$GC_AGENT" --if-status=open --assignee="" \
  --unset-metadata gc.execution_routed_to --unset-metadata gc.session_id --unset-metadata gc.session_name </dev/null 2>&1) || RC=$?
case "$RC" in
  0) ;;
  13) echo "$PROG: $BEAD changed after it was armed (no longer open and assigned to $GC_AGENT), so it was left as it is, armed for $ROUTE: $(said "$OUT" "gc bd update")" >&2
      exit 3 ;;
  *) stop "the write that releases $BEAD exited $RC, a failure of the store rather than a change to $BEAD, which is armed for $ROUTE: $(said "$OUT" "gc bd update")" ;;
esac
SRC=0
gc sling ${GC_RIG:+--rig "$GC_RIG"} "$ROUTE" "$BEAD" --on "$FORMULA" </dev/null >&2 || SRC=$?
if [ "$SRC" != 0 ]; then
  echo "$PROG: $BEAD went back unassigned, and gc sling exited $SRC, so its arm for $ROUTE pours it on the deferred-dispatch order's next pass once nothing holds it: $REASON"
  exit 0
fi
"$GCTK" bead disarm "$BEAD" --reason "refinery requeue: slung to $ROUTE on $FORMULA" </dev/null >&2 \
  || echo "$PROG: the arm on $BEAD was not removed, so it stays beside the run, and a deferred-dispatch pass that finds $BEAD ready while the run is live retires it" >&2
echo "$PROG: $BEAD went back to $ROUTE, unassigned: $REASON"
exit 0
