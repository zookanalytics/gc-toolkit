package scenario

import (
	"os"
	"testing"
	"time"

	"github.com/pelletier/go-toml/v2"
)

// The lesson-scenarios order makes one pass a day for the city, and kills it at
// a timeout a quarter hour past the pass's Deadline. A pass that reached
// Deadline stops its eval, which ends within the adapter's wait for it, then
// reads the store once and files, which takes seconds.
func TestTheOrder(t *testing.T) {
	raw, err := os.ReadFile("../../../orders/lesson-scenarios.toml")
	if err != nil {
		t.Fatal(err)
	}
	var o struct {
		Order struct {
			Trigger, Interval, Scope, Timeout, Exec string
			Enabled                                 *bool
		}
	}
	if err := toml.Unmarshal(raw, &o); err != nil {
		t.Fatal(err)
	}
	if o.Order.Trigger != "cooldown" || o.Order.Interval != "24h" || o.Order.Scope != "city" || o.Order.Enabled != nil {
		t.Errorf("trigger %q every %q, scope %q, enabled %v", o.Order.Trigger, o.Order.Interval, o.Order.Scope, o.Order.Enabled)
	}
	if want := `"${GCTK_BIN:-$GC_CITY_PATH/.gc/services/gctk/bin/gctk}" scenario run`; o.Order.Exec != want {
		t.Errorf("exec %q, want %q", o.Order.Exec, want)
	}
	if timeout, err := time.ParseDuration(o.Order.Timeout); err != nil || timeout < Deadline+15*time.Minute {
		t.Errorf("the order's timeout %q leaves a pass that reached its deadline of %s no quarter hour to file", o.Order.Timeout, Deadline)
	}
}
