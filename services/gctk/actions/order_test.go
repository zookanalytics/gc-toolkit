package actions

import (
	"os"
	"regexp"
	"slices"
	"testing"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/doctor"
)

// A pass whose two GitHub reads each run to their bound still leaves its
// filings most of the order's timeout, and the interval outlasts the timeout,
// so one pass ends before the next starts. The doctor records its last good
// run.
func TestTheOrder(t *testing.T) {
	const order = "actions-track"
	raw, err := os.ReadFile("../../../orders/" + order + ".toml")
	if err != nil {
		t.Fatal(err)
	}
	read := func(key string) time.Duration {
		m := regexp.MustCompile(`(?m)^` + key + ` = "([0-9]+[smh])"$`).FindSubmatch(raw)
		if m == nil {
			t.Fatalf("orders/%s.toml names no %s", order, key)
		}
		d, err := time.ParseDuration(string(m[1]))
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	timeout, interval := read("timeout"), read("interval")
	if 2*ReadBound >= timeout/2 {
		t.Errorf("two GitHub reads at their bound %s leave the filings less than half the order's timeout %s", ReadBound, timeout)
	}
	if interval <= timeout {
		t.Errorf("the interval %s does not outlast the timeout %s", interval, timeout)
	}
	if !slices.Contains(doctor.Monitors, order) {
		t.Errorf("the order %s is not among the doctor's monitors", order)
	}
}
