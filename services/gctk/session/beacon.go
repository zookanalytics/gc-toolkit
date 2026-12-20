package session

import "time"

// BeaconName is the name a session's beacon gives it: the session's alias, and
// its agent's name when it has none, which is how Gas City's SessionStart hook
// names it (buildPrimeContextWithIdentity in cmd/gc/cmd_prime.go at
// gastownhall/gascity 12c515e49a).
func BeaconName(alias, agent string) string {
	if alias != "" {
		return alias
	}
	return agent
}

// Beacon is the line Gas City's SessionStart hook opens a session's context
// with: the city's name in brackets, the session's name, a bullet and the time
// to the second, such as "[city] rig/pack.witness • 2026-12-19T01:02:03"
// (FormatBeaconAt in internal/runtime/beacon.go and prependHookBeacon in
// cmd/gc/cmd_prime.go at gastownhall/gascity 12c515e49a). It is empty when
// either name is, since the hook prints no beacon then.
func Beacon(city, name string, at time.Time) string {
	if city == "" || name == "" {
		return ""
	}
	return "[" + city + "] " + name + " \u2022 " + at.Format("2006-01-02T15:04:05")
}
