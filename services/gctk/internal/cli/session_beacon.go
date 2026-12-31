package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/session"
)

// sessionBeaconLong is beacon's help.
const sessionBeaconLong = `Prints the beacon of the session it runs in, the line Gas City's SessionStart
hook opens a session's context with when the session starts, as the context of
a SessionStart hook:

  {"hookSpecificOutput":{"hookEventName":"SessionStart","additionalContext":"<the beacon>"}}

The beacon is the city's name in brackets, the session's name, a bullet and the
time to the second, such as [city] rig/pack.witness • 2026-12-19T01:02:03. The
session's name is GC_ALIAS, else GC_AGENT, and the city's name is the one the
city's .gc/site.toml binds, else the one gc config show prints for the city at
the city's root, as Gas City names both in the beacon it prints.

It is for a hook that runs after a compaction, which summarizes the turn that
held the beacon Gas City printed at the start, so that the line opens the
compacted context again. It prints nothing of the session's prompt.

A process that has neither GC_ALIAS nor GC_AGENT set is not a session Gas City
started, such as a person's own session in a directory a Claude overlay was
copied into, so it prints nothing and runs no gc.

exit: 0 printed the beacon, or nothing for a process Gas City did not start
      1 the city's name could not be read, and stderr says why
      2 usage`

// hookContext is a hook's object that adds context, which a SessionStart and a
// PostToolUse hook print in one shape, the shape Gas City's own SessionStart
// hook prints it in (writeProviderHookContextForEvent in cmd/gc/hook_output.go
// at gastownhall/gascity 12c515e49a).
type hookContext struct {
	HookSpecificOutput struct {
		HookEventName     string `json:"hookEventName"`
		AdditionalContext string `json:"additionalContext"`
	} `json:"hookSpecificOutput"`
}

func newSessionBeaconCmd(stdout, stderr io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "beacon",
		Short: "print the line Gas City opens a session's context with, as a SessionStart hook's context",
		Long:  sessionBeaconLong,
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			return exit(sessionBeacon(os.Getenv, gascity.New().CityName, time.Now(), stdout, stderr))
		},
	}
}

// sessionBeacon prints the beacon for the session getenv names, in the city
// cityName names, at the time now.
func sessionBeacon(getenv func(string) string, cityName func() (string, error), now time.Time, stdout, stderr io.Writer) int {
	name := session.BeaconName(getenv("GC_ALIAS"), getenv("GC_AGENT"))
	if name == "" {
		return 0
	}
	city, err := cityName()
	if err != nil {
		fmt.Fprintf(stderr, "gctk session beacon: %v\n", err)
		return 1
	}
	var out hookContext
	out.HookSpecificOutput.HookEventName = "SessionStart"
	out.HookSpecificOutput.AdditionalContext = session.Beacon(city, name, now)
	if err := json.NewEncoder(stdout).Encode(out); err != nil {
		fmt.Fprintf(stderr, "gctk session beacon: the beacon could not be printed: %v\n", err)
		return 1
	}
	return 0
}
