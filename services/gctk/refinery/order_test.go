package refinery

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/doctor"
)

// The order kills its run at its timeout, so the look's read deadline and its
// event's bound end inside it, and the doctor records its last good run.
func TestTheOrder(t *testing.T) {
	const order = "refinery-queue-detect"
	raw, err := os.ReadFile("../../../orders/" + order + ".toml")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^timeout = "([0-9]+s)"$`).FindSubmatch(raw)
	if m == nil {
		t.Fatalf("orders/%s.toml names no timeout in seconds", order)
	}
	timeout, err := time.ParseDuration(string(m[1]))
	if err != nil {
		t.Fatal(err)
	}
	if Deadline+CallBound >= timeout {
		t.Errorf("the deadline %s and the event's bound %s reach the order's timeout %s", Deadline, CallBound, timeout)
	}
	if !slices.Contains(doctor.Monitors, order) {
		t.Errorf("the order %s is not among the doctor's monitors", order)
	}
}

// The act's order runs when the look's event fires, and its read deadline ends
// inside the order's timeout.
func TestTheActsOrder(t *testing.T) {
	raw, err := os.ReadFile("../../../orders/refinery-queue-report.toml")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^timeout = "([0-9]+s)"$`).FindSubmatch(raw)
	if m == nil {
		t.Fatal("orders/refinery-queue-report.toml names no timeout in seconds")
	}
	timeout, err := time.ParseDuration(string(m[1]))
	if err != nil {
		t.Fatal(err)
	}
	if Deadline >= timeout {
		t.Errorf("the deadline %s reaches the order's timeout %s", Deadline, timeout)
	}
	if want := `on = "` + EventType + `"`; !strings.Contains(string(raw), want) {
		t.Errorf("orders/refinery-queue-report.toml does not carry %s", want)
	}
}
