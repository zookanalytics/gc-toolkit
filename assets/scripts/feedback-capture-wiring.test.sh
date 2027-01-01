#!/usr/bin/env bash
# A pool session has no one at its terminal, so every turn typed there is text
# the city sends, and its wake nudge reads like a correction. The session
# decides whether a turn is feedback to file where its prompt's feedback
# section, template-fragments/file-feedback-observations.template.md, tells it
# to, so the section says which turns can carry the operator's words, and it
# sends the filing to the records skill, whose reference holds the call. This
# pins that text in the prompts the agents receive, the renders under
# generated/seed-audit/agents, which render-seed-audit.sh --check and the merge
# gate hold to their sources:
#
#   1. The polecat and polecat-codex renders say that a turn in the session's
#      own terminal is the city's text and never an operator correction, and
#      name the durable sources a pool session captures from.
#   2. Every render that carries the section, the converse sittings' among
#      them, tells a session the operator attends that it captures the
#      operator's own turns too, sends a correction to the records skill, and
#      forbids editing a prompt in response.
#   3. The records skill names its reference. A role whose prompt has no
#      feedback section, such as the mechanik or the keeper, meets two rules
#      only there: text the city sends is never an operator correction, and a
#      session never edits a prompt in response to feedback. The reference's
#      call, run under a stub gc, files a closed observation with both labels,
#      the metadata the observation contract sets and the body's sections.
#      The mechanik's render sends an operator correction to the same skill.
#
# The fragment is checked first, so a render that lacks a sentence its source
# carries reads as a stale render. Text is compared with its line breaks
# joined, so re-wrapping a paragraph passes and rewording one fails.
#
# Check 2 reads every render, so an edit to any agent's prompt template can
# break this suite without touching a path it names.
#
# run-tests-scope: tree
set -u
HERE="$(cd "$(dirname "$0")" && pwd)"
ROOT="$(cd "$HERE/../.." && pwd)"
FRAGMENT="$ROOT/template-fragments/file-feedback-observations.template.md"
RENDERS="$ROOT/generated/seed-audit/agents"
SKILL="$ROOT/skills/records/SKILL.md"
REFERENCE="$ROOT/skills/records/references/file-an-observation.md"
PASS=0; FAIL=0
ok()  { PASS=$((PASS + 1)); echo "ok   - $1"; }
bad() { FAIL=$((FAIL + 1)); echo "FAIL - $1"; }

joined() { tr '\n' ' ' <"$1" | tr -s ' '; }
carries() { case "$(joined "$1")" in *"$2"*) return 0 ;; esac; return 1; }

POOL_TERMINAL="A pool session, such as a polecat, has no one at its terminal by design, so every turn in its own terminal is the city's text: a configured nudge such as the wake nudge, a reminder, hook output, or another agent's \`gc session nudge\`."
POOL_NOT_OPERATOR="Such a turn is never an operator correction, even when it arrives as a user message and reads like one, so it files no observation."
POOL_SOURCES="A pool session captures only from durable sources: a PR review or comment, a rework's rejection reason, and a bead's notes."
ATTENDED="A session the operator attends, such as a converse sitting or mechanik, captures from those sources and from the operator's own turns."
TRIGGER="fix the instance in front of you, then file one observation before the turn ends (the \`records\` skill)."
NO_EDIT="never edit a prompt, fragment or skill in response to feedback"
CITY_TEXT="Text the city sends into your session, such as a nudge, a reminder or hook output, is never an operator correction, even when it arrives as a user message and reads like one."
POOL_SENTENCES=("$POOL_TERMINAL" "$POOL_NOT_OPERATOR" "$POOL_SOURCES")
EVERY_RENDER=("$ATTENDED" "$TRIGGER" "$NO_EDIT")
REFERENCE_RULES=("$CITY_TEXT" "$NO_EDIT")

[ -s "$FRAGMENT" ] || { echo "missing $FRAGMENT" >&2; exit 1; }
for s in "${POOL_SENTENCES[@]}" "${EVERY_RENDER[@]}"; do
  carries "$FRAGMENT" "$s" && ok "the feedback section says: ${s:0:72}…" \
    || bad "the feedback section lost: $s"
done

for agent in polecat polecat-codex; do
  render="$RENDERS/$agent.render.md"
  if [ ! -s "$render" ]; then
    bad "$agent has no render at $render"
    continue
  fi
  for s in "${POOL_SENTENCES[@]}"; do
    carries "$render" "$s" && ok "$agent's prompt says: ${s:0:60}…" \
      || bad "$agent's prompt lacks: $s (re-render with assets/scripts/render-seed-audit.sh if the fragment carries it)"
  done
done

WITH_SECTION=""
for render in "$RENDERS"/*.render.md; do
  grep -q '^## Feedback observations$' "$render" || continue
  agent=$(basename "$render" .render.md)
  WITH_SECTION="$WITH_SECTION $agent"
  for s in "${EVERY_RENDER[@]}"; do
    carries "$render" "$s" && ok "$agent's prompt says: ${s:0:60}…" \
      || bad "$agent's prompt carries the feedback section without: $s"
  done
done
for agent in polecat polecat-codex converse-claude-opus; do
  case " $WITH_SECTION " in
    *" $agent "*) ok "$agent's prompt carries the feedback section" ;;
    *) bad "$agent's prompt no longer carries the feedback section (found in:${WITH_SECTION:- none})" ;;
  esac
done

grep -qF 'references/file-an-observation.md' "$SKILL" \
  && ok "the records skill names its reference for filing an observation" \
  || bad "the records skill no longer names references/file-an-observation.md"
if [ -f "$REFERENCE" ] && [ ! -L "$REFERENCE" ]; then
  ok "the records skill's reference is a file of its own"
else
  bad "the records skill's reference is missing or a link: $REFERENCE"
fi
for s in "${REFERENCE_RULES[@]}"; do
  carries "$REFERENCE" "$s" && ok "the records skill's reference says: ${s:0:60}…" \
    || bad "the records skill's reference lost: $s"
done

TMP=$(mktemp -d "${TMPDIR:-/tmp}/gctk-feedback-capture-wiring-test.XXXXXX") || exit 1
trap 'rm -rf "$TMP"' EXIT
mkdir "$TMP/bin"
cat >"$TMP/bin/gc" <<'STUB'
#!/usr/bin/env bash
printf '%s\0' "$@" >"$STUB_ARGS"
cat >"$STUB_STDIN"
STUB
chmod +x "$TMP/bin/gc"
awk '
  /^```bash$/ { inb = 1; buf = ""; next }
  inb && /^```$/ { if (index(buf, "gc bd create \"obs: ")) { printf "%s", buf; exit } inb = 0; next }
  inb { buf = buf $0 "\n" }
' "$REFERENCE" >"$TMP/block" 2>/dev/null
ARGS=()
if [ -s "$TMP/block" ] \
  && STUB_ARGS="$TMP/args" STUB_STDIN="$TMP/stdin" PATH="$TMP/bin:$PATH" bash "$TMP/block" </dev/null \
  && [ -f "$TMP/args" ]; then
  while IFS= read -r -d '' a; do ARGS+=("$a"); done <"$TMP/args"
  ok "the reference's filing call runs"
else
  bad "the reference holds no filing call that runs (a bash block with gc bd create \"obs: …\")"
fi

values_of() { # <flag> — each argument that follows <flag>
  local i
  for ((i = 0; i + 1 < ${#ARGS[@]}; i++)); do
    [ "${ARGS[i]}" = "$1" ] && printf '%s\n' "${ARGS[i + 1]}"
  done
}
has_arg() { local a; for a in ${ARGS[@]+"${ARGS[@]}"}; do [ "$a" = "$1" ] && return 0; done; return 1; }

case "${ARGS[0]:-} ${ARGS[1]:-} ${ARGS[2]:-}" in
  "bd create obs: "*) ok "…it creates a bead titled obs: …" ;;
  *) bad "…it creates a bead titled obs: … (got: ${ARGS[0]:-} ${ARGS[1]:-} ${ARGS[2]:-})" ;;
esac
[ "$(values_of -t)" = task ] && ok "…of type task" || bad "…of type task (got: $(values_of -t))"
for label in learning observation; do
  values_of -l | grep -qx "$label" && ok "…labeled $label" || bad "…labeled $label"
done
{ has_arg --status=closed || [ "$(values_of --status)" = closed ]; } \
  && ok "…closed in the same create" || bad "…closed in the same create"
META=$(values_of --metadata)
printf '%s' "$META" | jq -e '
  .task_kind == "observation" and ."obs.source" == "self"
  and ."gc.outcome" == "recorded" and ."gc.work_outcome" == "no-op"
  and ((["obs.category", "obs.scope", "obs.directive", "obs.provenance"] - keys) == [])
' >/dev/null 2>&1 \
  && ok "…with the observation's metadata in one JSON object" \
  || bad "…with the observation's metadata in one JSON object (got: $META)"
if has_arg --stdin && [ -f "$TMP/stdin" ]; then
  for section in '## Statement' '## Quote' '## Proposed norm'; do
    grep -qx "$section" "$TMP/stdin" && ok "…and a body with $section" || bad "…and a body with $section"
  done
else
  bad "…and a body read from stdin"
fi

CORRECTION="When the operator corrects standing agent behavior, fix the instance, then file one observation before the turn ends (the \`records\` skill)."
carries "$RENDERS/mechanik.render.md" "$CORRECTION" && ok "the mechanik's prompt sends an operator correction to the records skill" \
  || bad "the mechanik's prompt lacks: $CORRECTION"

echo
echo "feedback-capture-wiring: $PASS passed, $FAIL failed"
[ "$FAIL" -eq 0 ]
