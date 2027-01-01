package epic

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/doctor"
)

// The order runs in every rig as it ships, once an hour, and runs the pass for
// its own rig. The pass keeps a deadline equal to the order's timeout, the
// point at which Gas City signals its process group, and the interval outlasts
// the timeout, so one pass ends before the next starts. The order files work
// and notices no problem, so it is no monitor of the doctor's.
func TestTheOrder(t *testing.T) {
	const path = "../../../orders/epic-evaluation.toml"
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	read := func(key string) string {
		m := regexp.MustCompile(`(?m)^` + key + ` = "([^"]+)"$`).FindSubmatch(raw)
		if m == nil {
			t.Fatalf("%s names no %s", path, key)
		}
		return string(m[1])
	}
	timeout, err := time.ParseDuration(read("timeout"))
	if err != nil {
		t.Fatal(err)
	}
	interval, err := time.ParseDuration(read("interval"))
	if err != nil {
		t.Fatal(err)
	}
	deadline, err := Deadline(read(DeadlineVar))
	if err != nil {
		t.Fatal(err)
	}
	if deadline != timeout {
		t.Errorf("the pass's deadline %s (%s) is not the order's timeout %s", deadline, DeadlineVar, timeout)
	}
	if d, _ := Deadline(DeadlineDefault); d != timeout {
		t.Errorf("the deadline a pass keeps with %s unset, %s, is not the order's timeout %s", DeadlineVar, DeadlineDefault, timeout)
	}
	if interval != time.Hour || interval <= timeout {
		t.Errorf("the interval %s is not an hour that outlasts the timeout %s", interval, timeout)
	}
	for _, want := range []string{
		`exec = "\"${GCTK_BIN:-$GC_CITY_PATH/.gc/services/gctk/bin/gctk}\" epic evaluate --rig \"$GC_RIG\""`,
		`scope = "rig"`, `trigger = "cooldown"`, "[order.env]",
	} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("%s does not carry %s", path, want)
		}
	}
	if regexp.MustCompile(`(?m)^(enabled|idempotent)\b`).Match(raw) {
		t.Errorf("%s sets enabled or idempotent: it runs in every rig as it ships, and it writes", path)
	}
	if slices.Contains(doctor.Monitors, "epic-evaluation") {
		t.Error("the order files work and notices no problem, so it is no monitor")
	}
}
