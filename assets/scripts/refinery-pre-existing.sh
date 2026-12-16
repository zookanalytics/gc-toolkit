#!/usr/bin/env bash
# refinery-pre-existing.sh — the refinery's path for a failed check that is
# already red on the target: track it once, mark it on the bead, and let the
# landing go ahead.
#
#   refinery-pre-existing.sh --bead <id> --check <test|lint|typecheck|setup|build>
#     (--test <function> | --target <path> | --lint <linter> <path>) [--log-file <file>]
#
# One call per failure: each failing test function, each failing target that
# has none, and each file a linter flagged. The key comes from
# preexisting-failure.sh, never from prose, so the gate that filed a tracker
# and the next one that meets the same red reach one bead, and every file one
# linter flags reaches that linter's one tracker. The lookup reads every live
# status, and a lookup that does not answer is unknown, never "none": nothing
# is filed and nothing lands. With no tracker, one is filed with the failure's
# evidence, read from --log-file or stdin: the check, where it ran, and its raw
# output. The filing sends it to the rig's polecat pool to be fixed
# (preexisting-failure.sh).
#
# A linter's tracker covers the files its sightings name: its description, its
# notes and the comments the gates that met the red left on it. That holds for
# the tracker the filing prints as well as the one the lookup finds, since the
# filing prints a tracker another gate filed after the lookup. A flagged file
# none of them names is not shown red on the target, so it is a finding the
# branch adds, even while that tracker is open: nothing is marked and nothing
# lands, and the refinery sends the work back as a failure its branch caused.
# A tracker this call files names the flagged file in its description. A
# sighting names a file by its whole repo-relative path, alone, after ./ or
# after the prepared tree's path, so a longer path that holds it names another
# file. What sets the path off from the text around it is listed at names,
# below. A sighting spelled from another checkout's root does not count, nor
# does a path set off any other way, such as by a comma with no space after
# it. Each costs the branch one trip back, and the refusal names the file.
#
# A tracker that is the bead itself, or the anchor it lands for, carries the
# failure the bead was sent to fix. That failure being red on the target too
# is no exemption, so nothing is marked and nothing lands, and the refinery
# sends the work back as a failure its branch caused.
#
# The bead must be assigned to this refinery ($GC_AGENT), and the refinery's
# tree for it must hold its branch (refinery-lib.sh). The tracker is then
# marked on the bead whose PR a review reads at the prepared head
# (`gctk rig pre-existing`): the bead's anchor_bead when it names one, else
# the bead. A mark that does not land changes nothing else, since a review at
# that head runs the suite itself.
#
# stdout: the tracker's id.
# Exit: 0 the failure is tracked, so the landing goes ahead · 1 no tracker was
#       found or filed, the tracker is the bead or its anchor, or no sighting
#       of the linter's tracker names the flagged file, so nothing lands; the
#       output says why · 2 usage
set -uo pipefail

PROG="refinery-pre-existing"
HERE="$(CDPATH='' cd -- "$(dirname -- "${BASH_SOURCE[0]:-$0}")" && pwd)"
# shellcheck source=bd-lib.sh
. "${GC_BD_LIB:-$HERE/bd-lib.sh}" || { echo "$PROG: cannot source bd-lib.sh beside this script" >&2; exit 1; }
# shellcheck source=refinery-lib.sh
. "$HERE/refinery-lib.sh" || { echo "$PROG: cannot source refinery-lib.sh beside this script" >&2; exit 1; }

usage() { echo "usage: $PROG --bead <id> --check <check> (--test <function> | --target <path> | --lint <linter> <path>) [--log-file <file>]" >&2; exit 2; }
BEAD=""; CHECK=""; KEY_ARGS=(); LOG_FILE=""
while [ $# -gt 0 ]; do
  case "$1" in
    --bead|--check|--log-file)
      [ "$#" -ge 2 ] || usage
      case "$1" in --bead) BEAD="$2" ;; --check) CHECK="$2" ;; *) LOG_FILE="$2" ;; esac
      shift 2 ;;
    --test|--target) [ "$#" -ge 2 ] && [ "${#KEY_ARGS[@]}" -eq 0 ] || usage; KEY_ARGS=("$1" "$2"); shift 2 ;;
    --lint) [ "$#" -ge 3 ] && [ "${#KEY_ARGS[@]}" -eq 0 ] || usage; KEY_ARGS=("$1" "$2" "$3"); shift 3 ;;
    -h|--help) sed -n '2,/^set -uo pipefail$/p' "$0" | sed '$d' | sed 's/^# \{0,1\}//'; exit 0 ;;
    *) echo "$PROG: unknown argument '$1'" >&2; usage ;;
  esac
done
[ -n "$BEAD" ] && [ -n "$CHECK" ] && [ "${#KEY_ARGS[@]}" -gt 0 ] || usage
case "$CHECK" in test|lint|typecheck|setup|build) ;; *) echo "$PROG: --check takes test, lint, typecheck, setup or build, not '$CHECK'" >&2; usage ;; esac

stop() { echo "$PROG: $1; nothing is filed, and $BEAD does not land" >&2; exit 1; }

# A lint finding is keyed by its linter alone, and the flagged file is what its
# tracker's sightings are read for. It is spelled as a linter prints it, with a
# trailing :<line>[:<col>] and a leading ./ dropped here, and the prepared
# tree's path in front of it dropped once that tree is read. An empty path, or
# a placeholder left unfilled, is a usage error, never a file no sighting names.
LINT_FILE=""
if [ "${KEY_ARGS[0]}" = --lint ]; then
  LINT_FILE=${KEY_ARGS[2]%%:[0-9]*}
  while [ "${LINT_FILE#./}" != "$LINT_FILE" ]; do LINT_FILE=${LINT_FILE#./}; done
  case "$LINT_FILE" in ''|*'<'*|*'>'*) usage ;; esac
  KEY_ARGS=(--lint "${KEY_ARGS[1]}")
fi

# sightings <tracker> — the text of the tracker's sightings: its description,
# its notes and each comment on it. Non-zero when either read did not answer.
sightings() {
  local row comments
  row=$(bd_json show "$1") || return 1
  printf '%s' "$row" | jq -e --arg id "$1" 'type == "array" and ((.[0].id // "") | tostring) == $id' >/dev/null 2>&1 || return 1
  comments=$(bd_json comments "$1") || return 1
  printf '%s' "$comments" | jq -e 'type == "array"' >/dev/null 2>&1 || return 1
  printf '%s' "$row" | jq -r '.[0] | (.description // ""), (.notes // "")'
  printf '%s' "$comments" | jq -r '.[] | (.text // "")'
}

# names <text> <file> <tree> — 0 when <text> names <file> by its whole
# repo-relative path, alone, after one or more ./ or after <tree> and a /.
# What sets a path off is the line's start or end, white space, a quote, a
# backtick or an asterisk, an opening bracket before it and a closing one after
# it. After it may also come a colon and a line number, or a period, comma,
# semicolon or colon followed by the line's end or by one of those. Any other
# character beside the path can belong to a longer one, which names another
# file.
names() {
  printf '%s\n' "$1" | F="$2" TREE="$3" awk '
    function edge(c, set) { return c == "" || index(set, c) > 0 }
    BEGIN {
      f = ENVIRON["F"]; n = length(f); tree = ENVIRON["TREE"] "/"; found = 0
      apart = " \t\r`\"*" sprintf("%c", 39); opens = apart "([{<"; closes = apart ")]}>"
    }
    {
      s = $0; off = 0
      while ((i = index(s, f)) > 0) {
        at = off + i
        pre = substr($0, 1, at - 1)
        if (tree != "/" && substr(pre, length(pre) - length(tree) + 1) == tree) pre = substr(pre, 1, length(pre) - length(tree))
        else while (substr(pre, length(pre) - 1) == "./") pre = substr(pre, 1, length(pre) - 2)
        a = substr($0, at + n, 1); b = substr($0, at + n + 1, 1)
        if (edge(substr(pre, length(pre)), opens) && (edge(a, closes) || (a == ":" && b ~ /[0-9]/) || (index(".,;:", a) > 0 && edge(b, closes)))) { found = 1; exit }
        s = substr(s, i + 1); off = at
      }
    }
    END { exit !found }'
}

HOME_DIR=$(refinery_home) || stop "the refinery's own worktree is unknown"
refinery_bead "$BEAD" || stop "$BEAD did not read"
[ -n "${GC_AGENT:-}" ] && [ "$(bead_field assignee)" = "$GC_AGENT" ] \
  || stop "$BEAD is assigned to $(bead_field assignee), not this refinery (${GC_AGENT:-GC_AGENT unset})"
refinery_require "$HOME_DIR" "$BEAD" "$(bead_meta branch)" || stop "this iteration did not prepare $BEAD"
case "$LINT_FILE" in "$PREP_TREE"/?*) LINT_FILE=${LINT_FILE#"$PREP_TREE"/} ;; esac
TARGET=$(bead_meta target)
[ -n "$TARGET" ] || TARGET=$(refinery_default_branch "$HOME_DIR") || TARGET="its target"

if [ -n "$LOG_FILE" ]; then
  LOG=$(cat -- "$LOG_FILE") || stop "the failure's log $LOG_FILE did not read"
else
  LOG=$(cat)
fi
[ -n "$(printf '%s' "$LOG" | tr -d '[:space:]')" ] || stop "no evidence of the failure was given, and a tracker with none cannot be judged"

PF="$HERE/preexisting-failure.sh"
KEY=$("$PF" key "${KEY_ARGS[@]}") || stop "no failure key was derived"
TRACKER=$("$PF" find "$KEY") || stop "the lookup of $KEY did not answer, which is not the same as no tracker"
IN_FILE=""
[ -z "$LINT_FILE" ] || IN_FILE=" in $LINT_FILE"
if [ -n "$TRACKER" ]; then
  echo "$PROG: $KEY is already tracked as $TRACKER" >&2
else
  TRACKER=$("$PF" file "$KEY" --message "Observed on $TARGET$IN_FILE while the refinery merged $BEAD, and classified as pre-existing on $TARGET rather than a regression from that branch.

## Failure

$LOG") || stop "no tracker was filed for $KEY"
  [ -n "$TRACKER" ] || stop "the filing of $KEY named no tracker"
  echo "$PROG: $KEY is tracked as $TRACKER, which the filing printed" >&2
fi

ANCHOR=$(bead_meta anchor_bead)
OWN=""
if [ "$TRACKER" = "$BEAD" ]; then
  OWN="$BEAD itself"
elif [ -n "$ANCHOR" ] && [ "$TRACKER" = "$ANCHOR" ]; then
  OWN="the anchor $BEAD lands for"
fi
if [ -n "$OWN" ]; then
  echo "$PROG: $KEY is tracked by $TRACKER, which is $OWN, so $BEAD was sent to fix that failure, and it still fails at the merged head. Nothing is marked, and $BEAD does not land: send it back as a failure its branch caused" >&2
  exit 1
fi

if [ -n "$LINT_FILE" ]; then
  SEEN=$(sightings "$TRACKER") || stop "the sightings of $TRACKER did not read, which is not the same as none naming $LINT_FILE"
  if ! names "$SEEN" "$LINT_FILE" "$PREP_TREE"; then
    echo "$PROG: $KEY is tracked by $TRACKER, and no sighting on it names $LINT_FILE, so nothing shows $TARGET flags that file: the finding is one $BEAD's branch adds. Nothing is marked, and $BEAD does not land: send it back as a failure its branch caused" >&2
    exit 1
  fi
fi

MARKED_ON="$ANCHOR"
[ -n "$MARKED_ON" ] || MARKED_ON="$BEAD"
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
( CDPATH='' cd -- "$PREP_TREE" && "$GCTK" rig pre-existing "$CHECK" --bead "$MARKED_ON" --commit "$PREP_HEAD" --tracker "$TRACKER" ) >&2 \
  || echo "$PROG: the mark on $MARKED_ON did not land; the landing goes on, and a review at $PREP_HEAD runs the suite itself" >&2
printf '%s\n' "$TRACKER"
