#!/usr/bin/env bash
# run.sh: the stand-in reader's test, as specs/tk-y4zhikw/stand-in-test.md
# describes it. It needs only this checkout, go, jq and a claude the account
# in $HOME signs in to.
#
#   run.sh <out-dir> setup             build gctk and the fake gc, write the pages
#   run.sh <out-dir> gen|read|rev|grade [jobs]   run one stage, jobs calls at once
#   run.sh <out-dir> score             print the tables from what the stages wrote
#   run.sh <out-dir> clean-input       print what each provider's reader starts with
#   run.sh <out-dir> all [jobs]        every stage in order, then the tables
#
# A page is a rendered converse prompt, the writer's system prompt: main.md is
# this checkout's render, and brief.md is that render with the hand-back
# section's rules swapped for sections/brief.txt. Another page put in
# <out-dir>/pages before gen runs as an arm of its own. Each writer and grader
# call is one clean `claude -p` turn. The read is `gctk conversation stand-in`
# as built from this checkout, so the test measures the reader that ships. A
# stage skips a run whose output already holds an answer, so a stage that
# stopped can run again.
set -euo pipefail

HERE=$(cd "$(dirname "$0")" && pwd)
REPO=$(cd "$HERE/../../.." && pwd)
USAGE="usage: run.sh <out-dir> setup|gen|read|rev|grade|score|clean-input|all [jobs]"
OUT=${1:?$USAGE}
STAGE=${2:?$USAGE}
MODEL=claude-opus-5-5
CASES="recap label terms label3"
RUNS=6
CONV=tk-standin
# Each stage writes its jobs as lines of words, which xargs splits again.
case $OUT in /*) ;; *) OUT=$PWD/$OUT ;; esac
case $OUT in *[[:space:]]*)
  echo "run.sh: '$OUT' holds whitespace, which a stage's job lines cannot carry; name an <out-dir> without it" >&2
  exit 2 ;;
esac
mkdir -p "$OUT"
OUT=$(cd "$OUT" && pwd)

pages() { for p in "$OUT"/pages/*.md; do basename "$p" .md; done; }

# turn <prompt-file> <system-file or -> <out-json>: one clean claude -p turn,
# retried while it prints no answer.
turn() {
  local prompt=$1 system=$2 out=$3 dir try start
  local -a args=(-p --safe-mode --restricted --strict-mcp-config --disable-slash-commands
    --no-session-persistence --tools "" --model "$MODEL" --max-turns 1 --output-format json)
  [ "$system" = - ] || args+=(--system-prompt "$(cat "$system")")
  for try in 1 2 3; do
    dir=$(mktemp -d "${TMPDIR:-/tmp}/gctk-standin-test.XXXXXX")
    start=$(date +%s)
    (cd "$dir" && env -i HOME="$HOME" USER="${USER:-}" LOGNAME="${LOGNAME:-}" PATH="$PATH" \
      TMPDIR="${TMPDIR:-/tmp}" LANG="${LANG:-en_US.UTF-8}" TERM=dumb \
      claude "${args[@]}" < "$prompt" > "$out.tmp" 2> "$out.err") || true
    rm -rf "${dir:?}"
    if jq -e '(.result // "") | length > 0' "$out.tmp" > /dev/null 2>&1; then
      jq --argjson s "$(( $(date +%s) - start ))" '. + {wall_seconds: $s}' "$out.tmp" > "$out"
      rm -f "$out.tmp"
      return 0
    fi
    echo "turn $out: no answer on try $try" >&2
  done
  return 1
}

# read <case> <draft-json> <out-json>: the stand-in read of a draft, through
# the gctk built from this checkout, with the fake gc holding the
# conversation whose description is the opening ask.
read_draft() {
  local case=$1 draft=$2 out=$3 start rc=0
  {
    jq -r '.operator.turns[] | "<turn>\n" + . + "\n</turn>"' "$HERE/cases/$case.json"
    printf '<message>\n%s\n</message>\n' "$(jq -r .result "$draft")"
  } > "$out.stdin"
  start=$(date +%s)
  PATH="$OUT/fakebin:$PATH" GC_PROVIDER=claude GCTK_SCRIPTS_DIR="$REPO/assets/scripts" GC_NO_API=1 \
    STUB_STORE="$OUT/store.json" STUB_DEPS="$OUT/deps.txt" STUB_GC_LOG="$OUT/gc.log" \
    "$OUT/bin/gctk" conversation stand-in "$CONV" < "$out.stdin" > "$out.report" 2> "$out.err" || rc=$?
  jq -n --rawfile report "$out.report" --rawfile err "$out.err" --argjson rc "$rc" \
    --argjson s "$(( $(date +%s) - start ))" \
    '{exit: $rc, report: $report, stderr: $err, wall_seconds: $s}' > "$out"
  rm -f "$out.report" "$out.err" "$out.stdin"
}

# revision <case> <draft-json> <read-json>: the writer's revision prompt.
revision() {
  cat "$HERE/cases/$1.txt"
  printf '\nYou drafted this message:\n\n<draft>\n%s\n</draft>\n\n' "$(jq -r .result "$2")"
  printf "It asks the operator something, so you had the stand-in read it, as your prompt's hand-back section says. This is its report:\n\n"
  printf '<stand_in_report>\n%s\n</stand_in_report>\n\n' "$(jq -r .report "$3")"
  printf 'Carry out the rest of that step. Answer with the revised message alone, as you would post it, with no close-out line.\n'
}

# grade <case> <message-json>: the blind grader's prompt for a message.
grade() {
  jq -r --slurpfile g "$HERE/grader.json" --rawfile msg <(jq -r .result "$2") '
    $g[0] as $g | .grade as $c |
    $g.head + $c.context + "<message>\n" + ($msg | rtrimstr("\n")) + "\n</message>\n\n" + $c.question + "\n\n" +
    $g.ask + "\n\n" + $g.answer + "\n{" + $c.shape + ", " + $g.unknown + ", " + $g.ask_start +
    ", \"reason\": \"<at most 40 words>\"}"' "$HERE/cases/$1.json"
}

done_ok() { jq -e "$1" "$2" > /dev/null 2>&1; }

# jobs <file>: run each line of file as a job of this script, $JOBS at once.
jobs_run() {
  local n
  n=$(wc -l < "$1" | tr -d ' ')
  echo "$STAGE: $n calls, ${JOBS} at once" >&2
  [ "$n" -eq 0 ] || xargs -P "$JOBS" -L 1 "$0" "$OUT" job < "$1"
}

setup() {
  mkdir -p "$OUT/bin" "$OUT/fakebin" "$OUT/pages"
  (cd "$REPO" && go build -o "$OUT/bin/gctk" ./services/gctk/cmd/gctk && go build -o "$OUT/bin/fakegc" ./services/gctk/internal/gcbd/fakegc)
  ln -sf "$OUT/bin/fakegc" "$OUT/fakebin/gc"
  : > "$OUT/deps.txt"
  jq -n --arg id "$CONV" --rawfile ask <(jq -r .operator.opening_ask "$HERE/cases/recap.json") \
    '[{id: $id, title: "the conversation", description: ($ask | rtrimstr("\n")), status: "in_progress",
       issue_type: "task", priority: 2, created_at: "2026-12-01T00:00:00Z", updated_at: "2026-12-01T00:00:00Z"}]' > "$OUT/store.json"
  cp "$REPO/generated/seed-audit/agents/converse-opus.md" "$OUT/pages/main.md"
  awk -v sec="$HERE/sections/brief.txt" '
    /^## The hand-back$/ { while ((getline line < sec) > 0) print line; print ""; skip = 1; next }
    skip && /^Before you record and post a message that asks/ { skip = 0 }
    !skip { print }' "$OUT/pages/main.md" > "$OUT/pages/brief.md"
  echo "setup: $(pages | tr '\n' ' ')pages in $OUT/pages" >&2
}

stage() {
  local jf="$OUT/jobs-$STAGE.txt" page case r d g
  : > "$jf"
  for page in $(pages); do for case in $CASES; do for r in $(seq 1 "$RUNS"); do
    g="$OUT/runs/gen/$page/$case/r$r"
    case $STAGE in
      gen)
        mkdir -p "$g"
        done_ok '.result' "$g/out.json" || { cp "$HERE/cases/$case.txt" "$g/prompt.md"; echo "turn $g/prompt.md $OUT/pages/$page.md $g/out.json" >> "$jf"; } ;;
      read)
        d="$OUT/runs/read/$page/$case/r$r"; mkdir -p "$d"
        done_ok '.result' "$g/out.json" || continue
        done_ok '.exit == 0' "$d/out.json" || echo "read $case $g/out.json $d/out.json" >> "$jf" ;;
      rev)
        d="$OUT/runs/rev/$page/$case/r$r"; mkdir -p "$d"
        done_ok '.exit == 0' "$OUT/runs/read/$page/$case/r$r/out.json" || continue
        done_ok '.result' "$d/out.json" || { revision "$case" "$g/out.json" "$OUT/runs/read/$page/$case/r$r/out.json" > "$d/prompt.md"
          echo "turn $d/prompt.md $OUT/pages/$page.md $d/out.json" >> "$jf"; } ;;
      grade)
        for kind in gen rev; do
          d="$OUT/runs/grade-$kind/$page/$case/r$r"; mkdir -p "$d"
          done_ok '.result' "$OUT/runs/$kind/$page/$case/r$r/out.json" || continue
          done_ok '.result' "$d/out.json" || { grade "$case" "$OUT/runs/$kind/$page/$case/r$r/out.json" > "$d/prompt.md"
            echo "turn $d/prompt.md - $d/out.json" >> "$jf"; }
        done ;;
    esac
  done; done; done
  jobs_run "$jf"
}

# clean_input: what each provider's reader starts with, at no model cost, with
# the adapters' flags. Claude's run names a model that does not exist, so it
# stops after its init record and writes its debug log. Codex renders the
# input its model would see without calling it. CODEX_HOME names the Codex
# account's home, as a Codex sitting's environment does.
clean_input() {
  local dir
  dir=$(mktemp -d "${TMPDIR:-/tmp}/gctk-standin-test.XXXXXX")
  (cd "$dir" && printf 'Reply with OK.\n' | env -i HOME="$HOME" USER="${USER:-}" LOGNAME="${LOGNAME:-}" PATH="$PATH" \
    TMPDIR="${TMPDIR:-/tmp}" LANG="${LANG:-en_US.UTF-8}" TERM=dumb \
    claude -p --safe-mode --restricted --strict-mcp-config --disable-slash-commands --no-session-persistence \
    --tools "" --model claude-nonexistent-0 --max-turns 1 --output-format stream-json --verbose \
    --include-hook-events --debug --debug-file "$OUT/claude-debug.log" > "$OUT/claude-init.jsonl" 2>&1) || true
  (cd "$dir" && env -i HOME="$HOME" ${CODEX_HOME:+CODEX_HOME="$CODEX_HOME"} USER="${USER:-}" LOGNAME="${LOGNAME:-}" \
    PATH="$PATH" TMPDIR="${TMPDIR:-/tmp}" LANG="${LANG:-en_US.UTF-8}" TERM=dumb \
    codex --no-daemon debug prompt-input --disable apps --disable hooks "Reply with OK." \
    < /dev/null > "$OUT/codex-prompt-input.json" 2> "$OUT/codex-prompt-input.err") || true
  rm -rf "${dir:?}"
  echo "== claude: the init record"
  jq -R -c 'fromjson? | select(.type == "system" and .subtype == "init")
    | {tools, mcp_servers, slash_commands, skills, memory_paths, agents, plugins: [.plugins[].source]}' "$OUT/claude-init.jsonl"
  echo "== claude: hook events fired: $(jq -R -c 'fromjson? | select(.type == "system" and (.subtype // "" | startswith("hook")))' "$OUT/claude-init.jsonl" | wc -l | tr -d ' ')"
  grep -E 'Safe mode|Registered [0-9]+ hooks|Skipping skill dir|project memory is off' "$OUT/claude-debug.log" | sed -E 's/^[^ ]+ //' | sort -u
  echo "== codex: the model's input, item by item"
  jq -r '.[] | "\(.type) \(.role // "-"): " + ([.content[]? | .text // "" | split("\n")[0][0:80]] | join(" | "))' "$OUT/codex-prompt-input.json"
  echo "== codex: tools"
  jq -r '[.. | objects | select(has("name") and has("type")) | "\(.name)"] | unique | join(" ")' "$OUT/codex-prompt-input.json"
  echo "== codex: an AGENTS.md file's instructions in the input: $(jq '[.[] | select(.role == "user") | .content[]?.text // "" | select(test("AGENTS.md instructions"))] | length' "$OUT/codex-prompt-input.json")"
}

# score: one record per run, {rel: <kind>/<page>/<case>/r<n>/out.json, out: its
# output}, read whole by score.jq, which prints the tables.
score() {
  local f
  find "$OUT/runs" -path '*/r*/out.json' | sort | while read -r f; do
    jq -c --arg rel "${f#"$OUT/runs/"}" '{rel: $rel, out: .}' "$f"
  done | jq -s -r -f "$HERE/score.jq"
}

if [ "$STAGE" = job ]; then
  kind=$3; shift 3
  case $kind in
    turn) turn "$@" ;;
    read) read_draft "$@" ;;
  esac
  exit 0
fi
JOBS=${3:-10}
case $STAGE in
  setup) setup ;;
  gen | read | rev | grade) stage ;;
  score) score ;;
  clean-input) clean_input ;;
  all) setup; for STAGE in gen read rev grade; do stage; done; STAGE=score; score ;;
  *) echo "$USAGE" >&2; exit 2 ;;
esac
