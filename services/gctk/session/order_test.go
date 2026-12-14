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
// event's bound end inside it. The order runs the verb once for the city on
// its cooldown, and the doctor records its last good run.
func TestTheOrder(t *testing.T) {
	raw, err := os.ReadFile("../../../orders/seat-progress-detect.toml")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^timeout = "([0-9]+s)"$`).FindSubmatch(raw)
	if m == nil {
		t.Fatal("orders/seat-progress-detect.toml names no timeout in seconds")
	}
	timeout, err := time.ParseDuration(string(m[1]))
	if err != nil {
		t.Fatal(err)
	}
	if Deadline+CallBound >= timeout {
		t.Errorf("the deadline %s and the event's bound %s reach the order's timeout %s", Deadline, CallBound, timeout)
	}
	for _, want := range []string{
		`exec = "\"${GCTK_BIN:-$GC_CITY_PATH/.gc/services/gctk/bin/gctk}\" session progress"`,
		`scope = "city"`, `trigger = "cooldown"`, `interval = "30m"`,
	} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("orders/seat-progress-detect.toml does not carry %s", want)
		}
	}
	if !slices.Contains(doctor.Monitors, "seat-progress-detect") {
		t.Error("the order, seat-progress-detect by its file's name, is not among the doctor's monitors")
	}
}

// The act's order runs the verb with --act once for the city when the look's
// event fires, with the pack's scripts named for its writer, and its read
// deadline ends inside the order's timeout. It notices nothing a look did not,
// so it is no monitor of the doctor's.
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
	for _, want := range []string{
		`exec = "GCTK_SCRIPTS_DIR=\"$PACK_DIR/assets/scripts\" \"${GCTK_BIN:-$GC_CITY_PATH/.gc/services/gctk/bin/gctk}\" session progress --act"`,
		`scope = "city"`, `trigger = "event"`, `on = "` + EventType + `"`,
	} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("orders/seat-progress-report.toml does not carry %s", want)
		}
	}
	if slices.Contains(doctor.Monitors, "seat-progress-report") {
		t.Error("the act's order is among the doctor's monitors")
	}
}

// The prompt-alert orders run the pass once for the city: one when Gas City
// escalates a seat and one when a prompt clears, since an order's event
// trigger names one event type. Each kills its run at its timeout, so the
// pass's deadline ends inside it, and neither gives the pass a recipient, so
// it mails the escalation recipient alone.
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
			Order struct {
				Trigger, On, Interval, Scope, Timeout, Exec string
				Enabled                                     *bool
				Env                                         map[string]string
			}
		}
		if err := toml.Unmarshal(raw, &o); err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		if o.Order.Trigger != "event" || o.Order.On != on || o.Order.Interval != "" || o.Order.Scope != "city" || o.Order.Enabled != nil {
			t.Errorf("%s: trigger %q on %q every %q, scope %q, enabled %v", file, o.Order.Trigger, o.Order.On, o.Order.Interval, o.Order.Scope, o.Order.Enabled)
		}
		if want := `"${GCTK_BIN:-$GC_CITY_PATH/.gc/services/gctk/bin/gctk}" session prompt-alert`; o.Order.Exec != want {
			t.Errorf("%s: exec %q, want %q", file, o.Order.Exec, want)
		}
		if len(o.Order.Env) != 0 {
			t.Errorf("%s: env %q", file, o.Order.Env)
		}
		timeout, err := time.ParseDuration(o.Order.Timeout)
		if err != nil || AlertDeadline >= timeout {
			t.Errorf("%s: the pass's deadline %s reaches the order's timeout %q", file, AlertDeadline, o.Order.Timeout)
		}
	}
}
