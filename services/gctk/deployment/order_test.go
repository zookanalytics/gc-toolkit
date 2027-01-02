package deployment

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/doctor"
)

// The GitHub read ends well inside the order's timeout, and the environment
// the order's env names is the one a report reads when its caller names none.
// The doctor records the order's last good run.
func TestTheOrder(t *testing.T) {
	const order = "production-deploy-report"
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
	if 2*ReadBound >= timeout {
		t.Errorf("the GitHub read's bound %s leaves the finding's writer less than its own share of the order's timeout %s", ReadBound, timeout)
	}
	if want := "GCTK_DEPLOYMENT_ENVIRONMENT = \"" + Environment + "\""; !strings.Contains(string(raw), want) {
		t.Errorf("orders/%s.toml does not carry %s", order, want)
	}
	if !slices.Contains(doctor.Monitors, order) {
		t.Errorf("the order %s is not among the doctor's monitors", order)
	}
}
