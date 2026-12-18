#!/usr/bin/env bash
# preexisting-failure.sh — `gctk failure`, the tracker of a failure already red
# on a base branch, under the name step text poured before mol-polecat-work
# called gctk still runs. It holds no logic: it passes its arguments to gctk
# failure, whose key, find and file take the ones this name took and answer as
# it answered. Every caller in the pack runs gctk failure itself, and this file
# goes once no open step's text calls it.
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
exec "$GCTK" failure "$@"
