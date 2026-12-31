package cli

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

// A send refused for what it asks exits 2 with the reason, before Gas City or
// the store is asked anything.
func TestBeadSendRefusesUsageBeforeAnyCall(t *testing.T) {
	log := stubLoggingGC(t, `{"rigs":[]}`)
	for name, tc := range map[string]struct {
		args []string
		want string
	}{
		"no target":              {[]string{"bead", "send", "tk-new", "--reason", "r"}, "send needs --to"},
		"no reason":              {[]string{"bead", "send", "tk-new", "--to", "gc-toolkit/gc-toolkit.polecat"}, "send needs --reason"},
		"the witness":            {[]string{"bead", "send", "tk-new", "--to", "gc-toolkit/gc-toolkit.witness", "--reason", "r"}, "gc mail send gc-toolkit/gc-toolkit.witness --notify"},
		"a bare pool":            {[]string{"bead", "send", "tk-new", "--to", "polecat", "--reason", "r"}, "nor a rig-qualified pool"},
		"a formula for an agent": {[]string{"bead", "send", "tk-new", "--to", "gc-toolkit.mechanik", "--on", "mol-x", "--reason", "r"}, "takes no --on, --merge or --var"},
	} {
		var out, errb bytes.Buffer
		if code := Run(tc.args, "test", &out, &errb); code != 2 || !strings.Contains(errb.String(), tc.want) {
			t.Errorf("%s exited %d, want 2 naming %q: %s", name, code, tc.want, errb.String())
		}
	}
	if raw, _ := os.ReadFile(log); len(raw) != 0 {
		t.Errorf("a refused send asked gc %q", raw)
	}
}

// A send of a bead no rig's store holds exits 4 with nothing written.
func TestBeadSendOfABeadNoRigHolds(t *testing.T) {
	stubLoggingGC(t, `{"rigs":[{"name":"gc-toolkit","path":"/rig","prefix":"tk"}]}`)
	var out, errb bytes.Buffer
	if code := Run([]string{"bead", "send", "zz-1", "--to", "gc-toolkit/gc-toolkit.polecat", "--reason", "r"}, "test", &out, &errb); code != 4 || !strings.Contains(errb.String(), "no rig's store holds zz-1") {
		t.Errorf("exited %d, want 4 naming the bead no rig holds: %s", code, errb.String())
	}
}

// The arm pours a formula alone: a bead goes to a named agent through the send.
func TestBeadArmTakesNoHandOff(t *testing.T) {
	stubLoggingGC(t, `{"rigs":[]}`)
	var out, errb bytes.Buffer
	if code := Run([]string{"bead", "arm", "tk-new", "--target", "gc-toolkit.mechanik", "--hand-off", "--reason", "r"}, "test", &out, &errb); code != 2 || !strings.Contains(errb.String(), "unknown flag: --hand-off") {
		t.Errorf("exited %d, want 2 for an unknown flag: %s", code, errb.String())
	}
}
