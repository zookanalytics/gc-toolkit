package cli

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/zookanalytics/gc-toolkit/services/gctk/epic"
	rtfake "github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity/fake"
)

// A pass refuses before it opens any store when its deadline does not read as
// an order's timeout, when no rig names the pool its evaluations go to, or when
// no city root names the directory of the rig's evaluation lock, and it files
// and sends nothing.
func TestEpicEvaluateRefusesBeforeItReads(t *testing.T) {
	for _, c := range []struct {
		name, timeout, rig, want string
		rootErr                  error
	}{
		{name: "a deadline that is no duration", timeout: "soon", want: epic.DeadlineVar},
		{name: "no rig", timeout: "300s", want: epic.ErrNoRig.Error()},
		{name: "no directory for the lock", timeout: "300s", rig: "gc-toolkit", want: "the rig's evaluation lock has no directory",
			rootErr: errors.New("no city root")},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv(epic.DeadlineVar, c.timeout)
			t.Setenv("GC_RIG", c.rig)
			rt := &rtfake.Runtime{RootErr: c.rootErr}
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
