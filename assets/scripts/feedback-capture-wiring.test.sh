#!/usr/bin/env bash
# A session files a feedback observation through the records skill, whose
# reference holds the call. The reference is a file of its own, and its call,
# run under a stub gc, files a closed observation with both labels, the
# metadata the observation contract sets and the body's sections.
#
# run-tests-scope: tree
set -u
HERE="$(cd "$(dirname "$0")" && pwd)"
ROOT="$(cd "$HERE/../.." && pwd)"
REFERENCE="$ROOT/skills/records/references/file-an-observation.md"
# shellcheck source=test-harness.sh
. "$HERE/test-harness.sh"   # its assertions only
PASS=0; FAIL=0

if [ -f "$REFERENCE" ] && [ ! -L "$REFERENCE" ]; then
  ok "the records skill's reference is a file of its own"
else
  bad "the records skill's reference is missing or a link: $REFERENCE"
fi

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

echo
echo "feedback-capture-wiring: $PASS passed, $FAIL failed"
[ "$FAIL" -eq 0 ]
