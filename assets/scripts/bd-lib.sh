#!/usr/bin/env bash
# bd-lib.sh — the guarded reads of the bead store, shared by every script that
# queries it, the read of a bead's human gates every reader of them makes and
# the order its open gates under one key are read in, the read of the bead a
# disposed bead names, whether two bead ids name one store, the read of an
# anchor's children and the backfill that joins them to it, the per-rig key an
# order's state lives under, the pass lock that lets an order run one pass at a
# time, and warn and die, which a script reports through. Sourced, never
# executed.
#
# A caller resolves this file beside itself and sources it:
#   # shellcheck source=bd-lib.sh
#   . "${GC_BD_LIB:-$SCRIPT_DIR/bd-lib.sh}" || { echo "$PROG: cannot source bd-lib.sh" >&2; exit 1; }
#
# Every read goes through `gc bd`, never `bd`: `bd` takes its store from the
# ambient environment, so a stale one answers from the wrong store or trips the
# circuit breaker (tools/lint-learned.d/raw-bd-invocation.sh). Both readers strip
# the `gc bd:` rig-store notice line (a store can emit it on stdout) and pipe the
# JSON through `scrub`, which strips the C0 bytes a JSON string may not carry raw
# — either contaminant otherwise aborts jq on the whole payload. `scrub` is a name
# resolved at call time, so the fenced copy below defines it for these helpers; a
# sourcing script keeps its own `# >>> control-char-scrub` block for its own direct
# scrubs, and the copies stay byte-identical (formula bodies carry no include
# mechanism, so an identical copy is the pack's sharing idiom for that block).

# >>> control-char-scrub
# A raw C0 byte inside a JSON string aborts jq on the whole payload, so every
# C0 byte (U+0000-U+001F) is scrubbed before jq, LF included. DEL and bytes
# above 0x1F pass through raw, which JSON permits; the output feeds jq, so
# dropping a structural LF or TAB just minifies.
scrub() { tr -d '\000-\037'; }
# <<< control-char-scrub

# warn <text...>, die <text> [status] — a script's report on stderr, under $PROG
# when it sets one and otherwise its file name without .sh. die then exits with
# the status it is given, else $DIE_STATUS when the script sets one, else 1.
warn() { local p="${0##*/}"; printf '%s: %s\n' "${PROG:-${p%.sh}}" "$*" >&2; }
die() { local p="${0##*/}"; printf '%s: %s\n' "${PROG:-${p%.sh}}" "$1" >&2; exit "${2:-${DIE_STATUS:-1}}"; }

# bd_json <gc-bd-args...> — one `gc bd` read as JSON, the `gc bd:` rig-store
# notice line stripped and control chars scrubbed. The notice (a store can emit
# it on stdout) is removed with a text-mode grep BEFORE scrub, while the newline
# that delimits its line still stands; one such line otherwise aborts jq on the
# whole payload. stdin is /dev/null so a call inside a `while read` loop cannot
# consume the loop's own driving input, the guard bd_list already carries.
#
# It prints and returns what `gc bd ... | grep -a -vE '^gc bd:' | scrub` would.
# A read whose only control byte is the newline that ends it, and with no notice
# at its start, is one line that grep keeps and scrub prints without that
# newline, so only another read goes through the two. Under pipefail the status
# is that pipeline's: grep's 1 when no line is left, which an empty read is,
# else gc's.
bd_json() {
  local raw line rc=0 pipe_rc
  { raw=$(r=0; gc bd "$@" --json </dev/null 2>/dev/null || r=$?; printf .; exit "$r") || rc=$?; } 2>/dev/null
  raw=${raw%.}
  if [ -z "$raw" ]; then [[ -o pipefail ]] || return 0; return 1; fi
  line=${raw%$'\n'}
  case "$line" in
    *[[:cntrl:]]*|'gc bd:'*)
      printf '%s' "$raw" | grep -a -vE '^gc bd:' | scrub
      pipe_rc=("${PIPESTATUS[@]}")
      [ "${pipe_rc[2]}" -eq 0 ] || return "${pipe_rc[2]}"
      [[ -o pipefail ]] || return 0
      [ "${pipe_rc[1]}" -eq 0 ] || return "${pipe_rc[1]}" ;;
    *) printf '%s' "$line"; [[ -o pipefail ]] || return 0 ;;
  esac
  return "$rc"
}

# row_meta <show-json> <key> — one metadata value off a `gc bd show --json` row,
# as a string. A key that is absent and a row that will not parse both read as
# empty.
row_meta() { printf '%s' "$1" | jq -r --arg k "$2" '(.[0].metadata[$k] // "") | tostring' 2>/dev/null; }

# row_meta_all <array> <show-json> — every metadata value off a `gc bd show
# --json` row, from one jq, into the associative array <array>, which it
# declares global and empties first. ${array[<key>]-} then reads what
# "$(row_meta <show-json> <key>)" gives: a key that is absent and a row that
# will not parse read as empty, and a value loses the newlines that end it, as
# a command substitution drops them. A script that reads several keys of one
# row reads them this way, with one jq for the row in place of one for each
# key. It needs bash 4.2 or later when it runs; sourcing the file does not run
# it. Returns 2, and declares nothing, for an array name that is not a name.
row_meta_all() {
  local _rma
  case "$1" in ''|[!A-Za-z_]*|*[!A-Za-z0-9_]*) return 2 ;; esac
  declare -gA "$1"
  eval "$1=()"
  _rma=$(printf '%s' "$2" | jq -r --arg a "$1" '.[0].metadata
    | if type == "object" then to_entries[] else empty end | select(.key != "")
    | "\($a)[\(.key | @sh)]=\((.value // "") | tostring | sub("\n+\\z"; "") | @sh)"' 2>/dev/null)
  eval "$_rma"
}

# _bd_call <gc-bd-args...> — the `gc bd` call bd_list, the human gate reads and
# the anchor-graph reads make. A script that pins its reads to one store
# redefines it after sourcing this file (liveness-sweep.sh adds its --db pin and
# per-call time bound), and those reads follow the pin.
_bd_call() { gc bd "$@"; }

# bd_list <gc-bd-list-args...> — a guarded array read. --limit=0 so a
# client-side filter sees every row; a non-zero exit or a non-array (an errored
# ledger) returns non-zero without printing, so a caller reads "could not tell"
# rather than an empty "none". stdin is /dev/null so a `gc bd list` inside a
# `while read` loop cannot consume the loop's own driving input.
bd_list() {
  local raw rc
  raw=$(_bd_call list "$@" --limit=0 --json </dev/null 2>/dev/null); rc=$?
  [ "$rc" -eq 0 ] && [ -n "$raw" ] || return 1
  # Strip the `gc bd:` rig-store notice (a store can emit it on stdout) with a
  # text-mode grep before scrub removes the newline that delimits its line; one
  # such line otherwise fails the type==array check below and reads as "could
  # not tell" on every call in a notice-emitting store. A read with no control
  # byte and no notice at its start is one line the two leave as it is.
  case "$raw" in
    *[[:cntrl:]]*|'gc bd:'*) raw=$(printf '%s' "$raw" | grep -a -vE '^gc bd:' | scrub) ;;
  esac
  printf '%s' "$raw" | jq -e 'type == "array"' >/dev/null 2>&1 || return 1
  printf '%s' "$raw"
}

# bd_human_gates <bead> — the bead's human gates: each bead its `blocks` edges
# reach whose issue_type is `gate` and whose await_type is `human`, open and
# closed alike. This is the one read every reader of a bead's human gates
# makes. It prints the rows `gc bd dep list <bead> --type blocks` returns, as
# one JSON array. For one bead, bd answers each edge with the whole row of the
# bead it reaches plus the edge's dependency_type, and these are the fields of
# that row the readers rely on: id, issue_type, await_type, await_id, status,
# assignee, title, description, created_at, close_reason and closed_at. bd
# leaves an empty field out, so a gate no person is assigned carries no
# assignee. A read that exits non-zero, or answers anything but an array, as bd
# answers a bead it cannot find, prints nothing and returns 1, so "no gate" and
# "could not read" stay apart. `bd gate list <bead>` is not this read: it
# returns the gates a bead reaches through an edge of any type, without saying
# which edge. A read with no control byte and no notice at its start is one
# line that the notice strip and scrub leave as it is.
bd_human_gates() {
  local raw
  raw=$(_bd_call dep list "$1" --type blocks --json </dev/null 2>/dev/null) || return 1
  case "$raw" in
    *[[:cntrl:]]*|'gc bd:'*) raw=$(printf '%s' "$raw" | grep -a -vE '^gc bd:' | scrub) ;;
  esac
  printf '%s' "$raw" | jq -ce 'if type == "array"
    then [ .[] | select((.issue_type // "") == "gate" and (.await_type // "") == "human") ]
    else error("not an array") end' 2>/dev/null
}

# $HUMAN_GATE_JQ — the one rule of which human gates still hold the bead they
# block, as jq defs in the in-variable convention standing-kinds.sh describes,
# so every reader prepends the same text. A human gate holds in every status but
# closed, pinned included, because only its resolve clears the question it asks;
# gctk's pr status reads a gate the same way. The defs:
#   human_gate             on one row: issue_type gate and await_type human
#   open_human_gate($k)    on one row: a human gate that still holds, and when $k
#                          is not "", one under that situation key
#   open_human_gates       on a listing array: the ids of its open human gates,
#                          for a reader that classifies many beads from one
#                          listing that includes gates (`gc bd list
#                          --include-gates`, `gc bd gate list`)
#   gates_blocking($ids)   on one row: the ids among $ids that its own blocks
#                          edges reach, the gates that hold the bead
#   blocked_by_any($ids)   on one row: whether gates_blocking($ids) names any
# shellcheck disable=SC2034  # read by the scripts that source this file
HUMAN_GATE_JQ='
  def human_gate: (.issue_type // "") == "gate" and (.await_type // "") == "human";
  def open_human_gate($k):
    human_gate
    and (((.status // "open") | tostring | ascii_downcase) != "closed")
    and ($k == "" or ((.await_id // "") | tostring) == $k);
  def open_human_gates: [ .[] | select(open_human_gate("")) | .id ];
  def gates_blocking($ids):
    [ .dependencies[]? | select((.type // "") == "blocks")
      | (.depends_on_id // "") as $d | select(($ids | index($d)) != null) | $d ];
  def blocked_by_any($ids): (gates_blocking($ids) | length) > 0;
'

# $DISPOSITION_JQ — the one reading of a bead's disposition: the bead a closed
# or disposed bead names through bd's own edge, `duplicates` onto its canonical
# or `supersedes` onto its successor (bead-rehome.sh writes one of the two, in
# the bead's own store). The defs read a row of either shape bd prints: a
# `gc bd list --json` row, whose edges carry `type` and `depends_on_id`, and a
# `gc bd show --json` row, whose edges carry `dependency_type` and the far
# bead's `id`. Only the list row carries an edge onto a bead in another rig's
# store: bd keeps such an edge unverified and `show` leaves it out, so a reader
# that must follow one reads the list row (bd_exact_row below).
#   disposition_edge   on one edge: a duplicates or supersedes edge
#   disposed_to        on one row: the bead its first such edge names, or ""
#   duplicate_to       on one row: the canonical its duplicates edge names, or ""
# shellcheck disable=SC2034  # read by the scripts that source this file
DISPOSITION_JQ='
  def edge_type: (.dependency_type // .type // "") | tostring;
  def edge_target: (.depends_on_id // .id // "") | tostring;
  def disposition_edge: edge_type as $t | $t == "duplicates" or $t == "supersedes";
  def disposed_to:
    [ .dependencies[]? | select(disposition_edge) | edge_target | select(. != "") ]
    | .[0] // "";
  def duplicate_to:
    [ .dependencies[]? | select(edge_type == "duplicates") | edge_target | select(. != "") ]
    | .[0] // "";
'

# bd_exact_row <bead> [<db>] — the bead's own `gc bd list` row, the read for a
# reader that follows a disposition, in a JSON array of that one row. `[]` means
# the store holds no such bead. gc bd routes an --id read to the store the id's
# prefix names, and <db>, a store's `.beads` path, names one outright. --all lifts
# bd's status filter, and the other flags lift the types it hides from a listing
# whatever the --id, so no bead reads as absent for what it is. A read that fails,
# or answers anything but a listing, prints nothing and returns 1, so "no such
# bead" and "could not read" stay apart.
bd_exact_row() {
  local raw
  # shellcheck disable=SC2086  # ${2:+--db "$2"} expands to 0 or 2 fields
  raw=$(_bd_call list --id "$1" --all --include-gates --include-infra --include-templates ${2:+--db "$2"} --json --limit 0 </dev/null 2>/dev/null) || return 1
  raw=$(printf '%s' "$raw" | grep -a -vE '^gc bd:' | scrub | jq -ce --arg id "$1" '
    if type == "array" then [ .[] | objects | select(((.id // "") | tostring) == $id) ]
    else error("not a listing") end' 2>/dev/null) || return 1
  printf '%s\n' "$raw"
}

# bd_disposed_to <bead> [<db>] — the bead <bead> names as its canonical or
# successor (disposed_to above), read through bd_exact_row. Prints the id, or
# nothing when the bead names none. A read that fails, or a bead the store does
# not hold, prints nothing and returns 1, so "not disposed" and "could not read"
# stay apart.
bd_disposed_to() {
  local row
  row=$(bd_exact_row "$@") || return 1
  printf '%s' "$row" | jq -er "$DISPOSITION_JQ"'
    if length == 0 then error("absent") else (.[0] | disposed_to) end' 2>/dev/null || return 1
}

# bd_same_store <id> <id> — whether two bead ids name one store, which a writer
# asks before it adds a blocks edge between them. An id's prefix, up to its
# first hyphen, names the store that holds it (types.ExtractPrefix in beads).
# bd's dep add stores a target its store cannot resolve without finding it, and
# the edge holds nothing, when both ids carry a prefix and the two differ
# (cmd/bd/dep.go). An id with no hyphen carries none, and bd then resolves it or
# refuses the add itself, so only two prefixes that differ answer no. Reads
# nothing.
bd_same_store() {
  case "$1" in *-*) ;; *) return 0 ;; esac
  case "$2" in *-*) ;; *) return 0 ;; esac
  [ "${1%%-*}" = "${2%%-*}" ]
}

# bd_open_human_gates <bead> [<key>] — the bead's human gates that still hold it
# (open_human_gate above), and with <key> only those under that situation key,
# as one JSON array of the rows bd_human_gates prints: the read for a reader
# that asks which open gates hold one bead. A gate read that does not answer
# prints nothing and returns 1, so "none open" and "could not read" stay apart.
bd_open_human_gates() {
  local gates
  gates=$(bd_human_gates "${1:-}") || return 1
  printf '%s' "$gates" | jq -c --arg k "${2:-}" "$HUMAN_GATE_JQ"'[ .[] | select(open_human_gate($k)) ]' 2>/dev/null
}

# bd_gates_open_under_key <key> — the open gates under a situation key, read
# from a bd_human_gates array on stdin and printed as one JSON array, first to
# last by when each was created, then id. Two stand when racing writers both
# filed. The first is the one a caller names: human-gate.sh's dedup prints it,
# and await-ruling.sh makes the work bead wait on it, so every writer and
# reader of one situation orders the gates here. created_at is read as a time,
# its fractional seconds and its offset included, because as text a time with
# a fraction sorts ahead of the whole second it follows, and one with an offset
# sorts by its local clock. A gate whose created_at is absent or does not read
# as an RFC 3339 time sorts after every gate whose does. Input that is not an
# array prints nothing and returns 1. Which gates are open is open_human_gate's
# rule, above.
bd_gates_open_under_key() {
  jq -ce --arg k "$1" "$HUMAN_GATE_JQ"'
    def created_order:
      ([ (.created_at // "") | tostring
         | capture("^(?<d>[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2})(?<f>\\.[0-9]+)?(?<z>Z|[+-][0-9]{2}:?[0-9]{2})$") ]
       | .[0]) as $m
      | (if $m == null then null
         else try (
           (($m.d + "Z") | fromdateiso8601)
           - (if $m.z == "Z" then 0
              else ($m.z | capture("^(?<s>[+-])(?<h>[0-9]{2}):?(?<mi>[0-9]{2})$")) as $o
                | (($o.h | tonumber) * 3600 + ($o.mi | tonumber) * 60)
                | if $o.s == "-" then -. else . end
              end)
         ) catch null end) as $sec
      | if $sec == null then [1, 0, 0]
        else [0, $sec, (("0" + ($m.f // "")) | tonumber)] end;
    if type == "array"
    then [ .[] | select(open_human_gate($k)) ]
         | sort_by(created_order, (.id // "" | tostring))
    else error("not an array") end' 2>/dev/null || return 1
}

# The anchor graph. A bead that hangs off a PR anchor names the anchor in
# anchor_bead, and that key is what makes it a child. Each child also has an
# edge onto its anchor, child -> anchor, the side parent-child uses, so the
# anchor's dependents include it. A pair with no edge is joined with a `related`
# edge, and a pair already carrying another type is joined by that edge.
#
# The live children are read by anchor_bead over the live statuses. That read
# scans only the live beads, and it is complete whatever filed the child, the
# edge or not. The closed children are read through the edge, one
# `gc bd dep list <anchor> --direction=up`, because an anchor_bead query that
# covers closed has no index to use and reads the whole closed ledger. A
# dependent is a closed child when its anchor_bead names the anchor. bd keeps
# one edge per ordered pair, so a child joined by another type (a `tracks`
# edge) is one too, and a bead moved to another anchor leaves the old
# one's set with its old edge still in place.
#
# The edge answers for the closed children only in a store marked joined:
# `gc bd kv` carries ANCHOR_JOINED_KEY, which tools/anchor-edges-backfill.sh
# --mark sets after a run that found no child missing its edge. An unmarked
# store reads its closed children by anchor_bead too. No pack writer files a
# child (lifecycle/lifecycle.toml, anchor_bead), so a marked store stays joined.
# A child filed without the edge still reads while it is live, and
# tools/anchor-edges-backfill.sh --check reports it.
#
# `related` holds nothing: it gates neither bd ready nor a close, and the
# evaluator reads the anchor's waits through gctk's waits, which takes only the
# edge types the store's blocked rule reads as a wait, never these.
ANCHOR_EDGE_TYPE=related
ANCHOR_JOINED_KEY=anchor_edges.joined
_BD_ANCHOR_STATUSES="open,in_progress,blocked,deferred,hooked,pinned,closed"

# _bd_store_joined — 0 when the store is marked joined (ANCHOR_JOINED_KEY in
# `gc bd kv`). An unset key and a read that did not answer are both non-zero,
# and either way the caller reads the closed children by anchor_bead, which is
# right whether the store is joined or not.
_bd_store_joined() {
  local found
  # `kv get` exits 1 for an unset key and still prints {"found": false}, so the
  # answer is read from the JSON, not the exit status.
  found=$(_bd_call kv get "$ANCHOR_JOINED_KEY" --json </dev/null 2>/dev/null | scrub | jq -r '
    if type == "object" and has("found")
    then (if .found == true and ((.value // "") | tostring) != "" then "1" else "0" end)
    else empty end' 2>/dev/null)
  [ -n "$found" ] || return 1
  [ "$found" = 1 ]
}

# _bd_anchor_up <anchor> — every dependent of <anchor>, of any edge type, as
# one array of bead rows. Non-zero without output = the store did not answer; an
# anchor that does not resolve is that too, never an empty set.
_bd_anchor_up() {
  local raw rc
  raw=$(_bd_call dep list "$1" --direction=up --json </dev/null 2>/dev/null); rc=$?
  [ "$rc" -eq 0 ] && [ -n "$raw" ] || return 1
  case "$raw" in *[[:cntrl:]]*) raw=$(printf '%s' "$raw" | scrub) ;; esac
  printf '%s' "$raw" | jq -e 'type == "array"' >/dev/null 2>&1 || return 1
  printf '%s' "$raw"
}

# bd_anchor_children <anchor> <status-csv> — the children of <anchor> in those
# statuses, as one array of bead rows: the bd_list contract, so non-zero without
# output means "could not tell", never "none". A row carries the bead's own
# fields and metadata, but not its outgoing .dependencies. No read writes. The
# live statuses are read by anchor_bead, and closed through the edge in a store
# marked joined, else by anchor_bead with them. The live read goes first, so a
# child that closes between the two reads is reported live rather than missed.
bd_anchor_children() {
  local anchor="${1:-}" statuses="${2:-}" s live="" closed="" rows='[]' up
  [ -n "$anchor" ] && [ -n "$statuses" ] || return 1
  for s in ${statuses//,/ }; do
    if [ "$s" = closed ]; then closed=1; else live="${live:+$live,}$s"; fi
  done
  if [ -z "$closed" ]; then
    bd_list --metadata-field anchor_bead="$anchor" --status="$live"; return
  fi
  if ! _bd_store_joined; then
    bd_list --metadata-field anchor_bead="$anchor" --status="$statuses"; return
  fi
  if [ -n "$live" ]; then
    rows=$(bd_list --metadata-field anchor_bead="$anchor" --status="$live") || return 1
  fi
  up=$(_bd_anchor_up "$anchor") || return 1
  # Both arrays ride stdin: an anchor's rows can carry long descriptions, and
  # one jq argument is bounded by the OS per-argument limit.
  printf '%s\n%s' "$rows" "$up" | jq -sc --arg a "$anchor" '
    .[0] as $live | ([ $live[] | (.id // "") | tostring ]) as $seen
    | $live + [ .[1][]
        | select(((.metadata.anchor_bead // "") | tostring) == $a)
        | select(((.status // "") | tostring | ascii_downcase) == "closed")
        | select(((.id // "") | tostring) as $i | any($seen[]; . == $i) | not) ]' 2>/dev/null
}

# _bd_on_pair <child> <anchor> — 0 when <child> has an edge onto <anchor>, of
# any type.
_bd_on_pair() {
  gc bd dep list "$1" --direction=down --json </dev/null 2>/dev/null | scrub \
    | jq -e --arg a "$2" 'type == "array" and any(.[]; (.id // "") == $a)' >/dev/null 2>&1
}

# _bd_join <child> <anchor> — one membership edge. A pair already joined, by
# this type or another, counts as joined. Non-zero prints bd's refusal.
_bd_join() {
  local err
  err=$(gc bd dep add "$1" "$2" --type "$ANCHOR_EDGE_TYPE" </dev/null 2>&1 >/dev/null) && return 0
  _bd_on_pair "$1" "$2" && return 0
  echo "bd-lib: could not join $1 to anchor $2: $(printf '%s' "${err:-bd gave no reason}" | tr '\n' ' ')" >&2
  return 1
}

# _bd_anchor_stamp <anchor> <children-json> <up-json> [--check] — join each
# child the up read does not show on its pair with <anchor>. A child on the pair
# already, whatever its type, is left out, because bd refuses a second type on a
# pair. Prints each id it joins, one per line; --check prints the ids it would
# join and writes nothing. The joins go in one `dep add --file` write, which bd
# commits as one transaction, so one refused pair refuses all of it; then each
# pair is joined alone, and only a pair bd refuses on its own is left out, with
# bd's reason printed. Exit 1 = a pair did not land; 2 = an input did not parse.
_bd_anchor_stamp() {
  local anchor="$1" check="${4:-}" missing edges k bad=0
  missing=$(printf '%s\n%s' "$2" "$3" | jq -rs --arg a "$anchor" '
    if (.[0] | type) != "array" or (.[1] | type) != "array" then error("unreadable") else . end
    | ([ .[1][] | (.id // "") | tostring ]) as $on
    | [ .[0][] | (.id // "") | tostring ] | unique | .[]
    | select(. != "" and . != $a) | . as $k | select(any($on[]; . == $k) | not)' 2>/dev/null) || return 2
  [ -n "$missing" ] || return 0
  if [ "$check" = --check ]; then printf '%s\n' "$missing"; return 0; fi
  edges=$(printf '%s\n' "$missing" | jq -Rc --arg a "$anchor" --arg t "$ANCHOR_EDGE_TYPE" \
    'select(. != "") | {from: ., to: $a, type: $t}' 2>/dev/null) || return 1
  if printf '%s\n' "$edges" | gc bd dep add --file - >/dev/null 2>&1; then
    printf '%s\n' "$missing"; return 0
  fi
  while IFS= read -r k; do
    [ -n "$k" ] || continue
    if _bd_join "$k" "$anchor"; then printf '%s\n' "$k"; else bad=1; fi
  done <<STAMP_EOF
$missing
STAMP_EOF
  return "$bad"
}

# bd_anchor_backfill <anchor> [--check] — read the anchor_bead children of
# <anchor>, every status, and join each one its up read does not reach
# (_bd_anchor_stamp). Prints the ids it joined, or with --check the ids it would
# join. Exit 1 = a join did not land; 2 = a read did not answer.
bd_anchor_backfill() {
  local anchor="${1:-}" check="${2:-}" up kids
  [ -n "$anchor" ] || return 2
  up=$(_bd_anchor_up "$anchor") || return 2
  kids=$(bd_list --metadata-field anchor_bead="$anchor" --status="$_BD_ANCHOR_STATUSES") || return 2
  _bd_anchor_stamp "$anchor" "$kids" "$up" "$check"
}

# Per-rig state and the pass lock. An order that runs once per rig keeps its
# state in a directory named for the rig, and a pass that must never overlap
# another over the same work holds a lock in that directory while it runs.

# state_key <readable> <identity> — a directory name for <identity> that reads
# as <readable>. A safe name that is its own identity is used as it is. Any
# other name is the safe form of <readable>, cut to 64 bytes, then a checksum of
# <identity>, so two identities never share a name and no name reaches outside
# the directory it is joined to.
state_key() {
  local readable="$1" identity="$2" safe
  safe="$(printf '%s' "$readable" | LC_ALL=C tr -c 'A-Za-z0-9._-' '_')"
  case "$safe" in ''|.|..) safe=rig ;; esac
  if [ "$safe" = "$readable" ] && [ "$readable" = "$identity" ] && [ "${#safe}" -le 64 ]; then
    printf '%s' "$safe"
  else
    printf '%s-%s' "${safe:0:64}" "$(printf '%s' "$identity" | cksum | cut -d' ' -f1)"
  fi
}

# rig_state_key — the state key of the rig this process runs for. The order
# runner sets GC_RIG and GC_RIG_ROOT together for a rig-scoped order (gascity
# cmd/gc/order_store.go), and the key is GC_RIG. With only GC_RIG_ROOT set, the
# root the store resolves from, the key is the root's last path element and a
# checksum of the whole root, so two roots that end in one name stay apart. With
# neither it is _unscoped.
rig_state_key() {
  local root
  if [ -n "${GC_RIG:-}" ]; then
    state_key "$GC_RIG" "$GC_RIG"
  elif [ -n "${GC_RIG_ROOT:-}" ]; then
    root="${GC_RIG_ROOT%/}"
    state_key "${root##*/}" "$GC_RIG_ROOT"
  else
    printf '_unscoped'
  fi
}

# take_pass_lock <dir> <stall-secs> — take the pass lock kept in <dir>: a
# non-blocking exclusive flock on <dir>/pass.lock, held on fd 9, with this
# process and the time it took the lock recorded in <dir>/pass.holder as
# "<pid> <epoch>". Returns 0 holding it; 1 when another pass holds it and took it
# no more than <stall-secs> ago; 2 when that pass took it longer ago than that;
# and 3 when no lock can be taken, because flock is not on PATH or the lock file
# cannot be created or opened. LOCK_NOTE names the holder for 1 and 2, as
# "pid <n>, <s>s elapsed", and the cause for 3. Only a 0 leaves fd 9 open.
#
# The lock depends on no bead surviving. The kernel releases it once no process
# has a descriptor on it, however each one exits, SIGKILL included. A descriptor
# a script opens stays open across exec, so every program the pass starts
# inherits fd 9. A program can outlive the pass that started it: a store read can
# bring up a Dolt server, and gc hands the descriptors it was given to what it
# starts. A program that kept fd 9 would hold the lock against every later pass,
# so a pass runs each program that can leave a process behind, a gc call or one
# of the pack's scripts, through pass_child.
# shellcheck disable=SC2034  # LOCK_NOTE is read by the scripts that source this file
take_pass_lock() {
  local dir="$1" stall="$2" lock="$1/pass.lock" holder="$1/pass.holder"
  local held_pid="" held_since="" elapsed=""
  LOCK_NOTE=""
  if ! command -v flock >/dev/null 2>&1; then
    LOCK_NOTE="flock not found on PATH"; return 3
  fi
  if ! mkdir -p "$dir" 2>/dev/null || ! ( : >> "$lock" ) 2>/dev/null; then
    LOCK_NOTE="cannot create $lock"; return 3
  fi
  exec 9>>"$lock" || { LOCK_NOTE="cannot open $lock"; return 3; }
  if flock -n 9; then
    printf '%s %s\n' "$$" "$(date -u +%s)" > "$holder" 2>/dev/null || true
    return 0
  fi
  exec 9>&-
  if [ -r "$holder" ]; then read -r held_pid held_since < "$holder" || true; fi
  case "$held_since" in
    ''|*[!0-9]*) ;;
    *) elapsed=$(( $(date -u +%s) - held_since )) ;;
  esac
  LOCK_NOTE="pid ${held_pid:-unknown}${elapsed:+, ${elapsed}s elapsed}"
  if [ -n "$elapsed" ] && [ "$elapsed" -gt "$stall" ]; then return 2; fi
  return 1
}

# pass_child <program> [args...] — run <program> for a pass that holds the pass
# lock, and return its status. <program> starts with fd 9 closed, so nothing it
# starts, or leaves running, holds the lock. The subshell it runs from keeps fd 9
# and waits on it, so the lock stays held while <program> runs, even after the
# pass that started it is killed by itself; the order runner stops a pass's whole
# process group (gascity cmd/gc/order_dispatch.go), <program> with it. The exit
# after <program> is what keeps bash from replacing the subshell with it. Name a
# program, not a shell function: bash closes fd 9 in the process it starts for a
# program, and a function runs in the subshell itself.
pass_child() { ( "$@" 9>&-; exit "$?" ); }
