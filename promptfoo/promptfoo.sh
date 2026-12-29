#!/usr/bin/env bash
# promptfoo.sh: promptfoo as the suite of lesson scenarios runs it, at the
# version package.json pins with the tree package-lock.json pins, from one
# install that every checkout on this machine shares. Each argument goes to
# promptfoo as it is, such as `eval -c promptfooconfig.yaml`.
#
# The install lives under the city's root, in .gc/promptfoo/, named for the
# version and a hash of package.json and package-lock.json, so a checkout at
# another pin installs beside it and replaces no other. The first run of a pin
# installs it with npm ci into a directory of its own, and only a whole install
# takes the pin's name, a link the first finished install makes, so a run that
# stops part way leaves nothing another run would take.
#
# promptfoo keeps every prompt it runs and every output in the store
# PROMPTFOO_CONFIG_DIR names, and each home keeps a store of its own when none
# is named. So a run names the store it writes: the city's for the suite's runs,
# a temporary directory for a run on a private record. SCENARIO_REPO, the
# checkout launch.sh reads instructions from, is this checkout unless set.
#
# Environment: GC_CITY_PATH (the city whose root holds the install) and
# PROMPTFOO_CONFIG_DIR, both required.
#
# exit: promptfoo's exit · 2 a variable is missing, or the install failed
set -uo pipefail

PROG="promptfoo.sh"
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)" || exit 2
[ -n "${GC_CITY_PATH:-}" ] ||
  { echo "$PROG: GC_CITY_PATH is not set: the install lives under the city's root" >&2; exit 2; }
[ -n "${PROMPTFOO_CONFIG_DIR:-}" ] ||
  { echo "$PROG: PROMPTFOO_CONFIG_DIR is not set: name the store this run writes every prompt and output to" >&2; exit 2; }

version="$(jq -er '.dependencies.promptfoo' "$here/package.json")" ||
  { echo "$PROG: $here/package.json pins no promptfoo" >&2; exit 2; }
key="$(cat "$here/package.json" "$here/package-lock.json" | git hash-object --stdin)" ||
  { echo "$PROG: could not hash $here/package.json and package-lock.json" >&2; exit 2; }
base="$GC_CITY_PATH/.gc/promptfoo"
pin="$base/$version-${key:0:12}"
bin="$pin/node_modules/.bin/promptfoo"

if [ ! -x "$bin" ]; then
  # A link whose install was removed names nothing, and the install below
  # makes it again.
  if [ -L "$pin" ] && [ ! -e "$pin" ]; then rm -f "$pin"; fi
  mkdir -p "$base" || exit 2
  tmp="$(mktemp -d "$pin.XXXXXX")" || exit 2
  cp "$here/package.json" "$here/package-lock.json" "$tmp/" || { rm -rf "$tmp"; exit 2; }
  if ! (cd "$tmp" && npm ci --no-audit --no-fund --loglevel=error >&2); then
    rm -rf "$tmp"
    echo "$PROG: npm ci of promptfoo $version failed" >&2
    exit 2
  fi
  # ln -n refuses a name that exists, a link to a directory included, so the
  # first whole install takes the name and one that finishes after it is
  # dropped. Without -n, ln would follow that link and make this one inside the
  # first install.
  ln -sn "${tmp##*/}" "$pin" 2>/dev/null || rm -rf "$tmp"
fi
[ -x "$bin" ] || { echo "$PROG: no promptfoo at $bin" >&2; exit 2; }

if [ -z "${SCENARIO_REPO:-}" ]; then
  SCENARIO_REPO="$(git -C "$here" rev-parse --show-toplevel)" ||
    { echo "$PROG: $here is in no git checkout, and SCENARIO_REPO is not set" >&2; exit 2; }
fi
export SCENARIO_REPO
exec "$bin" "$@"
