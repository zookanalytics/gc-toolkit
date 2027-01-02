package arm

import (
	"os"
	"regexp"
	"testing"
	"time"
)

// Each order that runs the start kills it at its timeout, so the start's
// deadline sits below that timeout, with room for the last sling it begins to
// run past its allowance.
func TestTheDeadlineSitsBelowTheOrdersTimeout(t *testing.T) {
	for _, file := range []string{"deferred-dispatch.toml", "deferred-dispatch-city-store.toml"} {
		path := "../../../orders/" + file
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		m := regexp.MustCompile(`(?m)^timeout = "([0-9]+s)"$`).FindSubmatch(raw)
		if m == nil {
			t.Fatalf("%s names no timeout in seconds", path)
		}
		timeout, err := time.ParseDuration(string(m[1]))
		if err != nil {
			t.Fatal(err)
		}
		if passDeadline+slingAllowance >= timeout {
			t.Errorf("%s: the start's deadline %s and one sling's allowance %s reach the order's timeout %s", path, passDeadline, slingAllowance, timeout)
		}
	}
}
