package arm

import (
	"os"
	"regexp"
	"testing"
	"time"
)

// Each order that runs the start kills it at its timeout, so the start's
// deadline sits below that timeout, with room for the last sling it begins to
// run past its allowance. Each runs this verb in the store its scope names: the
// rig's order in the store of each rig that imports it, and the city's order in
// the city's own store, which no rig's pass reads.
func TestTheDeadlineSitsBelowTheOrdersTimeout(t *testing.T) {
	for file, store := range map[string]struct{ db, scope string }{
		"deferred-dispatch.toml":            {`$GC_RIG_ROOT/.beads`, "rig"},
		"deferred-dispatch-city-store.toml": {`$GC_STORE_ROOT/.beads`, "city"},
	} {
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
		for _, want := range []string{`bead start-armed --db \"` + store.db + `\"`, `GCTK_SCRIPTS_DIR=\"$PACK_DIR/assets/scripts\"`, `scope = "` + store.scope + `"`, `trigger = "cooldown"`} {
			if !regexp.MustCompile(regexp.QuoteMeta(want)).Match(raw) {
				t.Errorf("%s does not carry %s", path, want)
			}
		}
		if regexp.MustCompile(`(?m)^no_work_gate\s*=`).Match(raw) {
			t.Errorf("%s opts out of the single-flight gate", path)
		}
	}
}
