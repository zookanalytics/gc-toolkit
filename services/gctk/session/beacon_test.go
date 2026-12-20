package session

import (
	"testing"
	"time"
)

// The beacon is Gas City's line: the city in brackets, the session's name, a
// bullet and the time to the second in the time's own zone, and nothing when
// either name is missing.
func TestBeacon(t *testing.T) {
	at := time.Date(2026, 12, 19, 1, 2, 3, 900_000_000, time.FixedZone("MST", -7*3600))
	if got, want := Beacon("city", "rig/pack.witness", at), "[city] rig/pack.witness \u2022 2026-12-19T01:02:03"; got != want {
		t.Errorf("Beacon = %q, want %q", got, want)
	}
	for _, tc := range []struct{ city, name string }{{"", "rig/pack.witness"}, {"city", ""}, {"", ""}} {
		if got := Beacon(tc.city, tc.name, at); got != "" {
			t.Errorf("Beacon(%q, %q) = %q, want no beacon", tc.city, tc.name, got)
		}
	}
}

// A session is named by its alias, and by its agent's name when it has none.
func TestBeaconName(t *testing.T) {
	for _, tc := range []struct{ alias, agent, want string }{
		{"rig/pack.sitting", "rig/pack.converse", "rig/pack.sitting"},
		{"", "ab-wisp-x1", "ab-wisp-x1"},
		{"", "", ""},
	} {
		if got := BeaconName(tc.alias, tc.agent); got != tc.want {
			t.Errorf("BeaconName(%q, %q) = %q, want %q", tc.alias, tc.agent, got, tc.want)
		}
	}
}
