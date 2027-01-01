package session

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/pelletier/go-toml/v2"

	"github.com/zookanalytics/gc-toolkit/services/gctk/doctor"
)

// The order kills its run at its timeout, so the look's read deadline and its
// event's bound end inside it, and the doctor records its last good run.
func TestTheOrder(t *testing.T) {
	const order = "seat-progress-detect"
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
	raw, err := os.ReadFile("../../../orders/seat-progress-report.toml")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^timeout = "([0-9]+s)"$`).FindSubmatch(raw)
	if m == nil {
		t.Fatal("orders/seat-progress-report.toml names no timeout in seconds")
	}
	timeout, err := time.ParseDuration(string(m[1]))
	if err != nil {
		t.Fatal(err)
	}
	if Deadline >= timeout {
		t.Errorf("the deadline %s reaches the order's timeout %s", Deadline, timeout)
	}
	if want := `on = "` + EventType + `"`; !strings.Contains(string(raw), want) {
		t.Errorf("orders/seat-progress-report.toml does not carry %s", want)
	}
}

// The prompt-alert orders run the pass, one when Gas City escalates a seat and
// one when a prompt clears. Each kills its run at its timeout, so the pass's
// deadline ends inside it.
func TestThePromptAlertOrders(t *testing.T) {
	for file, on := range map[string]string{
		"prompt-alert-on-escalation.toml": escalatedType,
		"prompt-alert-on-clear.toml":      clearedType,
	} {
		raw, err := os.ReadFile("../../../orders/" + file)
		if err != nil {
			t.Fatal(err)
		}
		var o struct {
			Order struct{ On, Timeout string }
		}
		if err := toml.Unmarshal(raw, &o); err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		if o.Order.On != on {
			t.Errorf("%s: on %q, want %q", file, o.Order.On, on)
		}
		timeout, err := time.ParseDuration(o.Order.Timeout)
		if err != nil || AlertDeadline >= timeout {
			t.Errorf("%s: the pass's deadline %s reaches the order's timeout %q", file, AlertDeadline, o.Order.Timeout)
		}
	}
}
