#!/usr/bin/env bash
# demo-repo-artifact.test.sh — hermetic coverage of the demo check's
# repo-artifact modality: which committed visuals `candidates` finds for a
# change, and what `deliver` attaches.
#
# A fixture repository carries a base commit and a change on top of it, laid
# out so each reason (changed, named, near) and each exclusion has one visual
# that only it decides. The script runs under `env -i` with a PATH of a stub gh
# and gc plus a symlink farm of the tools it calls, so `deliver` goes through
# the real demo-deliver.sh and pr-post.sh and stops at the stub gh, which keeps
# a copy of every file it is asked to attach. The anchor's PR summary is read
# through gctk built from this checkout, over the same stub gc.
set -u

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SUT="$HERE/demo-repo-artifact.sh"
[ -x "$SUT" ] || { echo "not found or not executable: $SUT" >&2; exit 2; }
command -v jq  >/dev/null 2>&1 || { echo "jq is required for this test" >&2; exit 2; }
command -v git >/dev/null 2>&1 || { echo "git is required for this test" >&2; exit 2; }

# shellcheck source=test-harness.sh
. "$HERE/test-harness.sh"   # its assertions only
FAIL=0
ok()    { if eval "$2"; then printf 'ok   - %s\n' "$1"; else printf 'FAIL - %s\n' "$1"; FAIL=1; fi; }
eq()    { if [ "$1" = "$2" ]; then printf 'ok   - %s\n' "$3"; else printf 'FAIL - %s\n     want: %s\n     got:  %s\n' "$3" "$2" "$1"; FAIL=1; fi; }
has()   { if contains "$2" "$1"; then printf 'ok   - %s\n' "$3"; else printf 'FAIL - %s\n     wanted substring: %s\n     in: %s\n' "$3" "$1" "$2"; FAIL=1; fi; }
hasnt() { if contains "$2" "$1"; then printf 'FAIL - %s\n     unwanted substring: %s\n     in: %s\n' "$3" "$1" "$2"; FAIL=1; else printf 'ok   - %s\n' "$3"; fi; }

TMPD="$(mktemp -d "${TMPDIR:-/tmp}/demo-repo-artifact-test.XXXXXX")"
trap 'rm -rf "$TMPD"' EXIT
HOMEDIR="$TMPD/home"; mkdir -p "$HOMEDIR"
RUNTMP="$TMPD/runtmp"; mkdir -p "$RUNTMP"
CAPTURE="$TMPD/capture"; mkdir -p "$CAPTURE"

FARM="$TMPD/farm"; mkdir -p "$FARM"
for c in bash sed tr head tail grep git jq dirname awk sort mktemp rm cat cp; do
  p="$(command -v "$c")" || { echo "test setup: required tool '$c' not found" >&2; exit 2; }
  ln -s "$p" "$FARM/$c"
done
STUBS="$TMPD/stubs"; mkdir -p "$STUBS"

# gh stub: `gh --version` answers a version with --attach; `gh pr comment` logs
# its argv to $GHLOG, copies each --attach file into $CAPTURE, and prints a
# comment URL, or fails when $GH_STUB_FAIL is set.
cat >"$STUBS/gh" <<'STUB'
#!/usr/bin/env bash
if [ "${1:-}" = "--version" ]; then echo "gh version 2.102.0 (2026-09-30)"; exit 0; fi
printf '%s\n' "$*" >>"${GHLOG:?}"
if [ "${1:-}" = "pr" ] && [ "${2:-}" = "comment" ]; then
  if [ -n "${GH_STUB_FAIL:-}" ]; then echo "stub gh: upload failed" >&2; exit 1; fi
  while [ $# -gt 0 ]; do
    if [ "$1" = "--attach" ] && [ $# -gt 1 ]; then cp "$2" "${CAPTURE:?}/"; fi
    shift
  done
  echo "https://github.com/acme/widgets/pull/77#issuecomment-1"
  exit 0
fi
exit 0
STUB
chmod +x "$STUBS/gh"

# gc stub: `gc rig list` names no rig, so the origin comes from GC_RIG_ROOT;
# `gc bd show` answers one bead whose description is $STUB_DESC and whose
# pr_number is 77, or fails when $STUB_SHOW_FAIL is set; `gc bd list`, gctk's
# read, answers the bead --id names with $STUB_SUM as its PR summary, or fails
# when $STUB_LIST_FAIL is set.
cat >"$STUBS/gc" <<'STUB'
#!/usr/bin/env bash
if [ "${1:-}" = "rig" ] && [ "${2:-}" = "list" ]; then echo '{"rigs":[]}'; exit 0; fi
if [ "${1:-}" = "bd" ] && [ "${2:-}" = "list" ]; then
  [ -n "${STUB_LIST_FAIL:-}" ] && { echo "stub gc: list failed" >&2; exit 1; }
  id=""
  while [ $# -gt 0 ]; do [ "$1" = "--id" ] && id="${2:-}"; shift; done
  jq -nc --arg id "$id" --arg s "${STUB_SUM:-}" \
    '[{id:$id, title:"the anchor", status:"open", metadata:({pr_number:"77"} + (if $s == "" then {} else {pr_summary:$s} end))}]'
  exit 0
fi
if [ "${1:-}" = "bd" ] && [ "${2:-}" = "show" ]; then
  [ -n "${STUB_SHOW_FAIL:-}" ] && { echo "stub gc: no such bead" >&2; exit 1; }
  jq -nc --arg id "${3:-}" --arg d "${STUB_DESC:-}" \
    '[{id:$id, title:"the anchor", description:$d, notes:null, metadata:{pr_number:"77"}}]'
  exit 0
fi
exit 0
STUB
chmod +x "$STUBS/gc"

# gctk, built from this checkout, reads the anchor's PR summary through the stub gc.
command -v go >/dev/null 2>&1 || { echo "go is required for this test: the anchor's PR summary is read through gctk" >&2; exit 2; }
( cd "$HERE/../../services/gctk" && go build -buildvcs=false -o "$TMPD/gctk" ./cmd/gctk ) >"$TMPD/gctk-build.log" 2>&1 \
  || { echo "gctk did not build: $(tail -3 "$TMPD/gctk-build.log")" >&2; exit 2; }
GCTK_BUILT="$TMPD/gctk"

# A broken awk, on PATH only for the case that asks for it: it fails the call
# that ranks the candidates, the one handed a visfile, and passes every other
# call to the real awk.
BROKEN="$TMPD/broken"; mkdir -p "$BROKEN"
cat >"$BROKEN/awk" <<STUB
#!/usr/bin/env bash
case " \$* " in *" visfile="*) echo "broken awk" >&2; exit 2 ;; esac
exec "$FARM/awk" "\$@"
STUB
chmod +x "$BROKEN/awk"

# A git whose history reads fail, on PATH only for the case that asks for it:
# it fails every `git log` and passes every other call to the real git.
NOLOG="$TMPD/nolog"; mkdir -p "$NOLOG"
cat >"$NOLOG/git" <<STUB
#!/usr/bin/env bash
case " \$* " in *" log "*) echo "broken git log" >&2; exit 128 ;; esac
exec "$FARM/git" "\$@"
STUB
chmod +x "$NOLOG/git"

# --- the fixture repository ------------------------------------------------
REPO="$TMPD/repo"; mkdir -p "$REPO"
g() { git -C "$REPO" -c commit.gpgsign=false -c user.name=fixture -c user.email=fixture@example.com -c core.hooksPath=/dev/null "$@"; }
put() { mkdir -p "$(dirname "$REPO/$1")"; printf '%s' "$2" >"$REPO/$1"; }
g init -q -b main
g remote add origin https://github.com/acme/widgets.git

put README.md 'readme'
put logo.png 'png:logo'
put escape.png 'png:escape'
put docs/flow.md 'The flow.'
put docs/img/flow.svg '<svg>base</svg>'
put docs/img/old.gif 'gif:old'
put docs/shots/Shot.PNG 'png:shot'
put app/src/App.tsx 'export {}'
put app/src/button.PNG 'png:button'
put app/docs/board.png 'png:board'
put app/src/deep/x/y/far.png 'png:deep'
put named/target.png 'png:target'
put named/rel.png 'png:rel'
put named/only-bak.png 'png:only-bak'
put 'named/hash#1.png' 'png:hash'
put other/far.png 'png:other'
put deep1/deep2/deep3/deep4/code.txt 'code'
put lfs/pointer.png "$(printf 'version https://git-lfs.github.com/spec/v1\noid sha256:%064d\nsize 12\n' 0)"
ln -s img/flow.svg "$REPO/docs/link.png"
put zz/icons/list.txt 'icons'
for i in 01 02 03 04 05 06 07 08 09 10 11 12 13 14 15 16 17 18 19 20 21 22 23 24 25; do
  put "zz/icons/i$i.png" "png:icon$i"
done
# Each commit a delivery's comment names carries its own author date, so the
# comment's date shows which commit it was read from.
g add -A && GIT_AUTHOR_DATE='2026-01-02T03:04:05Z' g commit -q -m base
BASE_SHORT=$(g rev-parse --short HEAD)

# The change: edits a source file, adds a screenshot, deletes a visual, and adds
# doc lines that name visuals in every form the scan reads or must ignore.
g checkout -q -b feature
put app/src/App.tsx 'export const x = 1'
put specs/tk-1/screenshots/after.png 'png:after'
g rm -q docs/img/old.gif
cat >>"$REPO/docs/flow.md" <<'MD'

![flow](img/flow.svg)
![shot](shots/Shot.PNG)
![after](../specs/tk-1/screenshots/after.png)
See named/target.png.
An old copy sits at named/only-bak.png.bak, and ghost.png is gone.
An escape: ../../escape.png
MD
g add -A && GIT_AUTHOR_DATE='2026-02-03T04:05:06Z' g commit -q -m feature
FEATURE=$(g rev-parse HEAD)
SHORT=$(g rev-parse --short HEAD)

g checkout -q -b feature2
put docs/img/flow.svg '<svg>later</svg>'
g add -A && GIT_AUTHOR_DATE='2026-03-04T05:06:07Z' g commit -q -m later
LATER_SHORT=$(g rev-parse --short HEAD)

# A change that moves one visual and copies another, editing neither.
g checkout -q -b moved main
mkdir -p "$REPO/moved" "$REPO/copies"
g mv named/target.png moved/target.png
cp "$REPO/logo.png" "$REPO/copies/logo.png"
g add -A && GIT_AUTHOR_DATE='2026-04-05T06:07:08Z' g commit -q -m moved
MOVED=$(g rev-parse HEAD)

# A visual whose name is also a glob that matches a second, later visual.
g checkout -q -b globbed main
put 'glob/a[1].png' 'png:literal'
g add -A && GIT_AUTHOR_DATE='2026-05-06T07:08:09Z' g commit -q -m glob-literal
GLOB_SHORT=$(g rev-parse --short HEAD)
put glob/a1.png 'png:match'
g add -A && GIT_AUTHOR_DATE='2026-06-07T08:09:10Z' g commit -q -m glob-match
GLOBBED=$(g rev-parse HEAD)

g checkout -q -b far main
put deep1/deep2/deep3/deep4/code.txt 'code, edited'
g add -A && g commit -q -m far
FAR=$(g rev-parse HEAD)

g checkout -q -b icons main
put zz/icons/list.txt 'icons, edited'
g add -A && g commit -q -m icons
ICONS=$(g rev-parse HEAD)

# One added line carrying a 128 KiB run of path characters, the shape of an
# inlined data URI, then a name.
g checkout -q -b long main
awk 'BEGIN { s = "A"; while (length(s) < 131072) s = s s; printf "url(data:image/png;base64,%s) see logo.png\n", s }' \
  >>"$REPO/deep1/deep2/deep3/deep4/code.txt"
g add -A && g commit -q -m long
LONG=$(g rev-parse HEAD)
g checkout -q feature

GHLOG="$TMPD/gh.log"
# run [STUB_DESC=..] [STUB_SHOW_FAIL=1] [GH_STUB_FAIL=1] [RANK_FAIL=1] [LOG_FAIL=1] -- <sut args...>
# Combined stdout and stderr are returned. Each call starts with an empty gh
# log, an empty capture dir and an empty TMPDIR.
run() {
  local desc="" showfail="" ghfail="" rankfail="" logfail="" sum="" listfail=""
  while [ $# -gt 0 ]; do
    case "$1" in
      STUB_DESC=*)      desc="${1#*=}" ;;
      STUB_SHOW_FAIL=*) showfail="${1#*=}" ;;
      STUB_SUM=*)       sum="${1#*=}" ;;
      STUB_LIST_FAIL=*) listfail="${1#*=}" ;;
      GH_STUB_FAIL=*)   ghfail="${1#*=}" ;;
      RANK_FAIL=*)      rankfail="${1#*=}" ;;
      LOG_FAIL=*)       logfail="${1#*=}" ;;
      --) shift; break ;;
      *) break ;;
    esac
    shift
  done
  : >"$GHLOG"; rm -rf "${CAPTURE:?}"/* "${RUNTMP:?}"/*
  ( cd "$REPO" && env -i \
      PATH="${rankfail:+$BROKEN:}${logfail:+$NOLOG:}$STUBS:$FARM" HOME="$HOMEDIR" GC_RIG_ROOT="$REPO" TMPDIR="$RUNTMP" \
      GHLOG="$GHLOG" CAPTURE="$CAPTURE" STUB_DESC="$desc" STUB_SHOW_FAIL="$showfail" \
      GH_STUB_FAIL="$ghfail" GCTK_BIN="$GCTK_BUILT" STUB_SUM="$sum" STUB_LIST_FAIL="$listfail" \
      bash "$SUT" "$@" 2>&1 )
}
lines() { printf '%s\n' "$@"; }
TAB=$(printf '\t')
blob() { g cat-file blob "$1:$2"; }

# --- candidates ------------------------------------------------------------

echo "# each visual is listed once under its strongest reason, in reason then distance order"
out="$(run STUB_DESC="The board now shows named/rel.png." -- candidates --base main --oid "$FEATURE" --anchor tk-anchor)"; rc=$?
eq "$rc" 0 "candidates exits 0 when it lists something"
want="$(lines \
  "changed${TAB}specs/tk-1/screenshots/after.png" \
  "named${TAB}docs/img/flow.svg" \
  "named${TAB}docs/shots/Shot.PNG" \
  "named${TAB}named/rel.png" \
  "named${TAB}named/target.png" \
  "near${TAB}app/src/button.PNG" \
  "near${TAB}escape.png" \
  "near${TAB}logo.png" \
  "near${TAB}app/docs/board.png" \
  "near${TAB}lfs/pointer.png" \
  "near${TAB}named/hash#1.png" \
  "near${TAB}named/only-bak.png" \
  "near${TAB}other/far.png")"
eq "$out" "$want" "changed, then named, then near by step count; a changed visual the doc also names stays changed; the deleted gif, the symlink, the unknown ghost.png and the three-step far.png are absent"

echo "# the anchor's text is a source of named visuals"
out="$(run -- candidates --base main --oid "$FEATURE")"; rc=$?
eq "$rc" 0 "candidates without --anchor exits 0"
has "near${TAB}named/rel.png" "$out" "without the anchor, named/rel.png is only near"
hasnt "named${TAB}named/rel.png" "$out" "…and is not named"

echo "# the anchor's PR summary is a source of named visuals"
out="$(run STUB_SUM="Shows named/rel.png in the board." -- candidates --base main --oid "$FEATURE" --anchor tk-anchor)"; rc=$?
eq "$rc" 0 "candidates with a summary that names a visual exits 0"
has "named${TAB}named/rel.png" "$out" "the summary names named/rel.png"
out="$(run STUB_LIST_FAIL=1 STUB_DESC="The board now shows named/rel.png." -- candidates --base main --oid "$FEATURE" --anchor tk-anchor)"; rc=$?
eq "$rc" 0 "a summary that cannot be read still exits 0"
has "could not read the PR summary of anchor tk-anchor" "$out" "it says the summary was not searched"
has "named${TAB}named/rel.png" "$out" "the anchor's other text is still searched"

echo "# an anchor that cannot be read is said, and the rest of the search stands"
out="$(run STUB_SHOW_FAIL=1 -- candidates --base main --oid "$FEATURE" --anchor tk-anchor)"; rc=$?
eq "$rc" 0 "an unreadable anchor still exits 0"
has "could not read anchor tk-anchor" "$out" "it says the anchor was not searched"
has "changed${TAB}specs/tk-1/screenshots/after.png" "$out" "the diff's own reasons still list"

echo "# --repo may name a subdirectory: paths stay relative to the repository root"
out_sub="$(run -- candidates --base main --oid "$FEATURE" --repo "$REPO/app/src")"
out_top="$(run -- candidates --base main --oid "$FEATURE")"
eq "$out_sub" "$out_top" "a subdirectory --repo lists the same root-relative paths"

echo "# a change with no visual changed, named or within two steps exits 3"
out="$(run -- candidates --base main --oid "$FAR")"; rc=$?
eq "$rc" 3 "nothing near the change exits 3"
has "no visual at $FAR is changed, named or near the diff" "$out" "it says nothing was found"
hasnt "${TAB}" "$out" "and lists nothing"

echo "# a ranking that fails is said, not taken for an empty list"
out="$(run RANK_FAIL=1 -- candidates --base main --oid "$FEATURE")"; rc=$?
eq "$rc" 1 "a failed ranking exits 1"
has "ranking the candidates failed" "$out" "it says the ranking failed"
hasnt "no visual at" "$out" "…and does not report an empty list"
eq "$(ls -A "$RUNTMP")" "" "a failed ranking leaves nothing in TMPDIR"

echo "# a long run of path characters is scanned in linear time"
start=$SECONDS
out="$(run -- candidates --base main --oid "$LONG")"; rc=$?
elapsed=$((SECONDS - start))
eq "$out" "named${TAB}logo.png" "the name after a 128 KiB data URI is found"
ok "the scan takes seconds, not minutes (took ${elapsed}s)" "[ '$elapsed' -lt 60 ]"

echo "# near is capped, nearest first, and the cut is counted"
out="$(run -- candidates --base main --oid "$ICONS")"; rc=$?
eq "$rc" 0 "a capped list exits 0"
listed="$(printf '%s\n' "$out" | grep -c "^near${TAB}")"
eq "$listed" 20 "at most 20 near visuals are listed"
has "near${TAB}zz/icons/i20.png" "$out" "the nearest come first: the icons beside the change"
hasnt "zz/icons/i21.png" "$out" "the 21st is cut"
hasnt "logo.png" "$out" "farther visuals are cut before nearer ones"
has "7 more visual(s) near the diff not listed" "$out" "the count cut is reported"

echo "# arguments and commits are checked"
out="$(run -- candidates --oid "$FEATURE")"; rc=$?
eq "$rc" 2 "a missing --base is a usage error"
out="$(run -- candidates --base main --oid "$FEATURE" --bogus)"; rc=$?
eq "$rc" 2 "an unknown flag is a usage error"
out="$(run -- candidates --base main --oid)"; rc=$?
eq "$rc" 2 "a flag with no value is a usage error"
out="$(run -- candidates --base main --oid 0000000000000000000000000000000000000000)"; rc=$?
eq "$rc" 1 "an oid that is not a commit exits 1"
has "is not a commit" "$out" "it names the bad commit"
out="$(run -- candidates --base no-such-branch --oid "$FEATURE")"; rc=$?
eq "$rc" 1 "a base that does not resolve exits 1"
out="$(run)"; rc=$?
eq "$rc" 2 "no subcommand is a usage error"
out="$(run -- explode)"; rc=$?
eq "$rc" 2 "an unknown subcommand is a usage error"
leftover="$(ls -A "$RUNTMP")"
eq "$leftover" "" "candidates leaves nothing in TMPDIR"

# --- deliver -----------------------------------------------------------------

echo "# deliver attaches the visual as the commit stores it, through demo-deliver.sh"
printf 'uncommitted edit' >"$REPO/docs/img/flow.svg"
out="$(run -- deliver --path docs/img/flow.svg --base main --oid "$FEATURE" --subject tk-sub)"; rc=$?
eq "$rc" 0 "deliver exits 0"
GH="$(cat "$GHLOG")"
has "pr comment 77" "$GH" "it comments on the subject's PR"
has "--repo github.com/acme/widgets" "$GH" "the post is pinned to our origin"
has "--attach $RUNTMP/" "$GH" "the attachment is a file written for this delivery"
has "<!-- gc:city -->" "$GH" "the post carries the city's mark, so it went through pr-post.sh"
ok "the attachment keeps the file's name" "[ -f '$CAPTURE/flow.svg' ]"
eq "$(cat "$CAPTURE/flow.svg" 2>/dev/null)" "$(blob "$FEATURE" docs/img/flow.svg)" "the bytes are the reviewed commit's, not the working tree's edit"
has "delivered docs/img/flow.svg to the PR of tk-sub" "$out" "it reports the delivery"
eq "$(ls -A "$RUNTMP")" "" "the written files are removed after delivery"
g checkout -q -- docs/img/flow.svg

echo "# the comment dates the visual by the commit that last changed it, not by the reviewed commit"
has "The committed visual \`docs/img/flow.svg\`, attached so it renders inline. This PR does not change it. It was last changed in $BASE_SHORT on 2026-01-02." "$GH" "a visual the change leaves alone says so, with the base commit that last changed it"
hasnt "in $SHORT" "$GH" "…and the reviewed commit is not given as its last change"
has "to the PR of tk-sub. This PR does not change it. It was last changed in $BASE_SHORT on 2026-01-02." "$out" "the report says where it came from too"

echo "# what the change does to the visual decides what the comment says"
out="$(run -- deliver --path specs/tk-1/screenshots/after.png --base main --oid "$FEATURE" --subject tk-sub)"; rc=$?
eq "$rc" 0 "a visual the change adds delivers"
has "This PR adds it. It was last changed in $SHORT on 2026-02-03." "$(cat "$GHLOG")" "an added visual says so, with the commit that added it"
out="$(run -- deliver --path docs/img/flow.svg --base main --oid feature2 --subject tk-sub)"; rc=$?
eq "$rc" 0 "a visual the change edits delivers"
has "This PR edits it. It was last changed in $LATER_SHORT on 2026-03-04." "$(cat "$GHLOG")" "an edited visual says so, with the commit that edited it"
out="$(run -- deliver --path moved/target.png --base main --oid "$MOVED" --subject tk-sub)"; rc=$?
eq "$rc" 0 "a moved visual delivers"
has "This PR moves it from \`named/target.png\` without changing its content. It was last changed in $BASE_SHORT on 2026-01-02." "$(cat "$GHLOG")" "a moved visual predates the change, and the comment says so"
out="$(run -- deliver --path copies/logo.png --base main --oid "$MOVED" --subject tk-sub)"; rc=$?
eq "$rc" 0 "a copied visual delivers"
has "This PR copies it from \`logo.png\` without changing its content. It was last changed in $BASE_SHORT on 2026-01-02." "$(cat "$GHLOG")" "a copied visual predates the change, and the comment says so"

echo "# a name that is also a glob names only itself"
out="$(run -- deliver --path 'glob/a[1].png' --base main --oid "$GLOBBED" --subject tk-sub)"; rc=$?
eq "$rc" 0 "a name with glob characters delivers"
has "This PR adds it. It was last changed in $GLOB_SHORT on 2026-05-06." "$(cat "$GHLOG")" "its last change is its own commit, not the later one that added the glob/a1.png it matches"
eq "$(cat "$CAPTURE/a[1].png" 2>/dev/null)" "png:literal" "…and the bytes are its own"

echo "# the bytes come from --oid, not from a later commit"
out="$(run -- deliver --path docs/img/flow.svg --base main --oid "$FEATURE" --subject tk-sub)"; rc=$?
eq "$(cat "$CAPTURE/flow.svg" 2>/dev/null)" "<svg>base</svg>" "an older --oid delivers its own version"
out="$(run -- deliver --path docs/img/flow.svg --base main --oid feature2 --subject tk-sub)"; rc=$?
eq "$(cat "$CAPTURE/flow.svg" 2>/dev/null)" "<svg>later</svg>" "a later --oid delivers the later version"

echo "# a leading ./ is accepted"
out="$(run -- deliver --path ./docs/shots/Shot.PNG --base main --oid "$FEATURE" --subject tk-sub)"; rc=$?
eq "$rc" 0 "./ path delivers"
ok "the upper-case visual is attached" "[ -f '$CAPTURE/Shot.PNG' ]"

echo "# a '#' in the name is not handed to gh, which reads it as alt text"
out="$(run -- deliver --path 'named/hash#1.png' --base main --oid "$FEATURE" --subject tk-sub)"; rc=$?
eq "$rc" 0 "a name with '#' delivers"
ok "the attached name has no '#'" "[ -f '$CAPTURE/hash_1.png' ]"
eq "$(cat "$CAPTURE/hash_1.png" 2>/dev/null)" "png:hash" "…and carries the committed bytes"

echo "# --body leads the comment, and where the visual came from still follows"
out="$(run -- deliver --path logo.png --base main --oid "$FEATURE" --subject tk-sub --body "the new logo")"; rc=$?
eq "$rc" 0 "a custom body delivers"
has "the new logo

The committed visual \`logo.png\`, attached so it renders inline. This PR does not change it. It was last changed in $BASE_SHORT on 2026-01-02." "$(cat "$GHLOG")" "the custom body comes first, then where the visual came from"

echo "# a delivery that cannot say where the visual came from posts nothing"
out="$(run LOG_FAIL=1 -- deliver --path docs/img/flow.svg --base main --oid "$FEATURE" --subject tk-sub)"; rc=$?
eq "$rc" 1 "a history read that fails exits 1"
has "cannot find the commit that last changed 'docs/img/flow.svg'" "$out" "it says why"
eq "$(cat "$GHLOG")" "" "nothing is posted"
eq "$(ls -A "$RUNTMP")" "" "nothing is left in TMPDIR"

echo "# refusals post nothing"
out="$(run -- deliver --path docs/flow.md --base main --oid "$FEATURE" --subject tk-sub)"; rc=$?
eq "$rc" 1 "a file GitHub does not show inline is refused"
has "is not an image or video" "$out" "it says why"
eq "$(cat "$GHLOG")" "" "nothing is posted for it"
out="$(run -- deliver --path docs/img/old.gif --base main --oid "$FEATURE" --subject tk-sub)"; rc=$?
eq "$rc" 1 "a visual the commit no longer has is refused"
has "is not a file at $FEATURE" "$out" "it says the file is not at the commit"
out="$(run -- deliver --path docs/img --base main --oid "$FEATURE" --subject tk-sub)"; rc=$?
eq "$rc" 1 "a directory is refused"
out="$(run -- deliver --path lfs/pointer.png --base main --oid "$FEATURE" --subject tk-sub)"; rc=$?
eq "$rc" 1 "a Git LFS pointer is refused"
has "Git LFS" "$out" "it names Git LFS"
eq "$(cat "$GHLOG")" "" "nothing is posted for the pointer"
out="$(run -- deliver --path docs/link.png --base main --oid "$FEATURE" --subject tk-sub)"; rc=$?
eq "$rc" 1 "a symlink is refused"
has "is a symlink" "$out" "it says the path is a symlink"
out="$(run -- deliver --path ../escape.png --base main --oid "$FEATURE" --subject tk-sub)"; rc=$?
eq "$rc" 1 "a path outside the root is refused"
has "must be a path from the repository root" "$out" "it says the path must be root-relative"
out="$(run -- deliver --path /logo.png --base main --oid "$FEATURE" --subject tk-sub)"; rc=$?
eq "$rc" 1 "an absolute path is refused"
eq "$(cat "$GHLOG")" "" "nothing is posted for a bad path"
out="$(run -- deliver --path logo.png --base no-such-branch --oid "$FEATURE" --subject tk-sub)"; rc=$?
eq "$rc" 1 "a base that does not resolve exits 1"
eq "$(cat "$GHLOG")" "" "nothing is posted for it"
out="$(run -- deliver --path logo.png --base main --oid "$FEATURE")"; rc=$?
eq "$rc" 2 "a missing --subject is a usage error"
out="$(run -- deliver --base main --oid "$FEATURE" --subject tk-sub)"; rc=$?
eq "$rc" 2 "a missing --path is a usage error"
out="$(run -- deliver --path logo.png --oid "$FEATURE" --subject tk-sub)"; rc=$?
eq "$rc" 2 "a missing --base is a usage error"

echo "# a failed attach is demo-deliver.sh's failure, passed through"
out="$(run GH_STUB_FAIL=1 -- deliver --path logo.png --base main --oid "$FEATURE" --subject tk-sub)"; rc=$?
eq "$rc" 1 "a gh failure exits 1"
hasnt "delivered logo.png" "$out" "no delivery is reported"
eq "$(ls -A "$RUNTMP")" "" "the written file is removed after a failed delivery too"

echo
if [ "$FAIL" -eq 0 ]; then echo "PASS: all demo-repo-artifact assertions passed"; else echo "FAIL: demo-repo-artifact had failures"; fi
exit "$FAIL"
