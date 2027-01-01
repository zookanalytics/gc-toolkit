package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/zookanalytics/gc-toolkit/services/gctk/epic"
	rtfake "github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity/fake"
)

// A pass refuses before it opens any store when its deadline does not read as
// an order's timeout, or when no rig names the pool its evaluations go to, and
// it files and sends nothing.
func TestEpicEvaluateRefusesBeforeItReads(t *testing.T) {
	for _, c := range []struct {
		name, timeout, want string
	}{
		{"a deadline that is no duration", "soon", epic.DeadlineVar},
		{"no rig", "300s", epic.ErrNoRig.Error()},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv(epic.DeadlineVar, c.timeout)
			t.Setenv("GC_RIG", "")
			rt := &rtfake.Runtime{}
			var out, errb bytes.Buffer
			if code := epicEvaluate("", false, rt, &out, &errb); code != evaluateExitFailed {
				t.Fatalf("exit %d, want %d; stderr %q", code, evaluateExitFailed, errb.String())
			}
			if !strings.Contains(errb.String(), c.want) || !strings.Contains(errb.String(), "Nothing is filed or sent") {
				t.Errorf("stderr %q does not name %q and that nothing was filed", errb.String(), c.want)
			}
			if out.Len() != 0 || len(rt.Slings()) != 0 {
				t.Errorf("the refusal printed %q and slung %v", out.String(), rt.Slings())
			}
		})
	}
}
