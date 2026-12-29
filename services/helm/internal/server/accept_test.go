package server

// Tests for the accept write route, POST /helm/accept. open_test.go and
// actuate_test.go hold the shared write middleware; these hold where accept
// differs: its answer is gctk bead accept's stdout and then each line it said on
// stderr, its refusal is the last stderr line, and any run that ended drops the
// rig board's cache, since Accept can refuse after its own writes. The lines are
// gctk bead accept's own, as services/gctk/internal/cli/bead_recommend.go and
// services/gctk/recommendation print them.

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

const (
	acceptAnswer = "gctk bead accept: answered tk-g1 with the operator's yes to tk-anc's recommendation (acceptance 0123456789abcdef): send the fix to a polecat. After the yes: starts mol-polecat-work on tk-anc\n"
	acceptWarned = "gctk bead accept: warning: a live sitting holds conversation tk-c1 on tk-anc or replying to the recommendation's question. Accept answers the question anyway, and that sitting learns it at its sign-off\n"
	acceptFinish = "gctk bead accept: tk-anc carries an acceptance an earlier Accept left unfinished (0123456789abcdef); finishing it\n"
	acceptStood  = "gctk bead accept: tk-anc still waits on tk-dep, so mol-polecat-work does not start ahead of it. The question tk-g1 is open again, back on the board. Discuss it: gc-helm engage tk-anc\n"
)

// Accept's answer leads the message, and each line it said as it went follows,
// with the prefix that names the tool taken off.
func TestAcceptAnswersWithWhatItSaid(t *testing.T) {
	f := &fakeActuator{res: ToolResult{Stdout: acceptAnswer, Stderr: acceptWarned}}
	rr := serveOpen(t, f, actuateReq("accept", `{"bead":"tk-g1"}`))
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%s)", rr.Code, rr.Body.String())
	}
	got := decodeActuate(t, rr)
	want := "answered tk-g1 with the operator's yes to tk-anc's recommendation (acceptance 0123456789abcdef): send the fix to a polecat. After the yes: starts mol-polecat-work on tk-anc\n" +
		"warning: a live sitting holds conversation tk-c1 on tk-anc or replying to the recommendation's question. Accept answers the question anyway, and that sitting learns it at its sign-off"
	if got.Verb != "accept" || got.Bead != "tk-g1" || got.Message != want {
		t.Errorf("answer = %+v, want accept on tk-g1 with message %q", got, want)
	}
	if calls := f.seenCalls(); len(calls) != 1 || calls[0] != (actCall{"accept", "tk-g1"}) {
		t.Errorf("actuator saw %+v, want one accept on tk-g1", calls)
	}
}

// A refusal is the last line Accept said, since it says what it did as it goes
// and why it stopped at its end. The first would name what it did, not why
// nothing started.
func TestAcceptRefusalIsItsLastLine(t *testing.T) {
	f := &fakeActuator{res: ToolResult{ExitCode: 4, Stderr: acceptFinish + acceptStood}}
	rr := serveOpen(t, f, actuateReq("accept", `{"bead":"tk-g1"}`))
	if rr.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422 (body=%s)", rr.Code, rr.Body.String())
	}
	body := decodeErr(t, rr)
	want := "tk-anc still waits on tk-dep, so mol-polecat-work does not start ahead of it. The question tk-g1 is open again, back on the board. Discuss it: gc-helm engage tk-anc"
	if body.Reason != reasonVerbFailed || body.Error != want {
		t.Errorf("refusal = %+v, want %s with %q", body, reasonVerbFailed, want)
	}
}

// Accept's exits map as any verb's but open's do: a sling that poured nothing,
// a bead with no recommendation and a refusal are the request's own, and an
// acceptance lock that could not be taken is the environment's.
func TestAcceptExitCodesMap(t *testing.T) {
	for _, tc := range []struct {
		code   int
		status int
		reason string
	}{
		{1, http.StatusUnprocessableEntity, reasonVerbFailed},
		{2, http.StatusUnprocessableEntity, reasonVerbFailed},
		{3, http.StatusServiceUnavailable, reasonEnvironment},
		{4, http.StatusUnprocessableEntity, reasonVerbFailed},
	} {
		t.Run(fmt.Sprint(tc.code), func(t *testing.T) {
			f := &fakeActuator{res: ToolResult{ExitCode: tc.code, Stderr: "gctk bead accept: why it stopped\n"}}
			rr := serveOpen(t, f, actuateReq("accept", `{"bead":"tk-g1"}`))
			if rr.Code != tc.status {
				t.Fatalf("status = %d, want %d", rr.Code, tc.status)
			}
			if body := decodeErr(t, rr); body.Reason != tc.reason || body.Error != "why it stopped" {
				t.Errorf("body = %+v, want %s with the line Accept said", body, tc.reason)
			}
		})
	}
}

// Any accept that ran drops the rig board's cache, whatever it exited, and so
// does one that timed out: Accept can answer its question and then refuse,
// reopening the question or leaving the acceptance for the next Accept to
// finish, so the row the operator clicked may read otherwise now. A write tool
// that could not run at all wrote nothing, and leaves the cache.
func TestAcceptDropsTheRigBoardCacheOnceItRan(t *testing.T) {
	for _, tc := range []struct {
		name  string
		f     *fakeActuator
		reads int
	}{
		{"accepted", &fakeActuator{res: ToolResult{Stdout: acceptAnswer}}, 2},
		{"refused after its answer", &fakeActuator{res: ToolResult{ExitCode: 4, Stderr: acceptStood}}, 2},
		{"a sling that poured nothing", &fakeActuator{res: ToolResult{ExitCode: 1, Stderr: "gctk bead accept: gc sling failed\n"}}, 2},
		{"timed out", &fakeActuator{err: fmt.Errorf("%w after 2m0s", ErrToolTimeout)}, 2},
		{"could not run", &fakeActuator{err: fmt.Errorf("%w: gctk: no such file", ErrToolUnavailable)}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reads := &rigReads{}
			s := newRigServer(reads)
			s.actuator = tc.f
			get(t, s, "/helm/rigs/gc-toolkit")
			s.Handler().ServeHTTP(httptest.NewRecorder(), actuateReq("accept", `{"bead":"tk-g1"}`))
			get(t, s, "/helm/rigs/gc-toolkit")
			if reads.reads != tc.reads {
				t.Errorf("the rig was read %d times, want %d", reads.reads, tc.reads)
			}
		})
	}
}
