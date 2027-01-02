package mail

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/pelletier/go-toml/v2"
)

// Each mail-notify order kills its run at its timeout, so the pass's deadline
// ends inside it. Each wakes the sessions of every converse template the pack
// ships and each rig's witness, whose mail is its only work, and of no other
// agent.
func TestTheOrders(t *testing.T) {
	entries, err := os.ReadDir("../../../agents")
	if err != nil {
		t.Fatal(err)
	}
	var converse []string
	for _, e := range entries {
		if e.IsDir() && strings.HasPrefix(e.Name(), "converse-") {
			converse = append(converse, e.Name())
		}
	}
	if len(converse) == 0 {
		t.Fatal("the pack ships no converse template under agents/")
	}
	woken := append(slices.Clone(converse), "witness")
	slices.Sort(woken)
	for _, file := range []string{"mail-notify-on-send.toml", "mail-notify-on-reply.toml", "mail-notify-reconcile.toml"} {
		raw, err := os.ReadFile(filepath.Join("../../../orders", file))
		if err != nil {
			t.Fatal(err)
		}
		var o struct {
			Order struct {
				Timeout string
				Env     map[string]string
			}
		}
		if err := toml.Unmarshal(raw, &o); err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		timeout, err := time.ParseDuration(o.Order.Timeout)
		if err != nil || Deadline >= timeout {
			t.Errorf("%s: the pass's deadline %s reaches the order's timeout %q", file, Deadline, o.Order.Timeout)
		}
		agents := strings.Fields(o.Order.Env["GCTK_MAIL_NOTIFY_AGENTS"])
		slices.Sort(agents)
		if !slices.Equal(agents, woken) {
			t.Errorf("%s: GCTK_MAIL_NOTIFY_AGENTS names %q, and the pack's converse templates and its witness are %q", file, agents, woken)
		}
	}
}
