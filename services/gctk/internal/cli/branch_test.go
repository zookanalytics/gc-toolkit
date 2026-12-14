package cli

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

// A call that names a store is a usage error, refused before anything is
// asked, because the verb works in the store gc routes the bead to
// (bringCurrent).
func TestBranchBringCurrentRefusesAStoreOverrideBeforeAnyCall(t *testing.T) {
	log := stubLoggingGC(t, `{"rigs":[]}`)
	t.Setenv("GC_RIG", "gc-toolkit")
	var out, errb bytes.Buffer
	if code := Run([]string{"branch", "bring-current", "tk-req", "--db", t.TempDir()}, "test", &out, &errb); code != 1 {
		t.Fatalf("exit %d, want 1: %s", code, errb.String())
	}
	if !strings.Contains(errb.String(), "unknown flag: --db") {
		t.Errorf("stderr = %q, want the unknown flag named", errb.String())
	}
	if raw, _ := os.ReadFile(log); len(raw) != 0 {
		t.Errorf("a refused call asked gc %q", raw)
	}
}
