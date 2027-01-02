package scenario

import (
	"os"
	"testing"
	"time"

	"github.com/pelletier/go-toml/v2"
)

// The lesson-scenarios order kills its pass at a timeout at least a quarter
// hour past the pass's Deadline. A pass that reached Deadline stops its eval,
// which ends within the adapter's wait for it, then reads the store once and
// files, which takes seconds.
func TestTheOrder(t *testing.T) {
	raw, err := os.ReadFile("../../../orders/lesson-scenarios.toml")
	if err != nil {
		t.Fatal(err)
	}
	var o struct {
		Order struct{ Timeout string }
	}
	if err := toml.Unmarshal(raw, &o); err != nil {
		t.Fatal(err)
	}
	if timeout, err := time.ParseDuration(o.Order.Timeout); err != nil || timeout < Deadline+15*time.Minute {
		t.Errorf("the order's timeout %q leaves a pass that reached its deadline of %s no quarter hour to file", o.Order.Timeout, Deadline)
	}
}
