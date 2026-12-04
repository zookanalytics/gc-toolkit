package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/arm"
	"github.com/zookanalytics/gc-toolkit/services/gctk/session"
	"github.com/zookanalytics/gc-toolkit/services/helm/internal/rigboard"
)

// rigGC answers the rig board's rig list for one rig.
type rigGC struct{}

func (rigGC) JSON(_ context.Context, out any, args ...string) error {
	if len(args) >= 2 && args[0] == "rig" && args[1] == "list" {
		return json.Unmarshal([]byte(`{"rigs":[{"name":"gc-toolkit","path":"/city/rigs/gc-toolkit"}]}`), out)
	}
	return errors.New("rigGC answers no " + strings.Join(args, " "))
}

// rigReads stands in for the read of a rig's store: a document holding one
// task, or its failure, and the count of reads.
type rigReads struct {
	mu    sync.Mutex
	reads int
	fail  error
}

func (r *rigReads) read(_ context.Context, rig rigboard.Rig, _ func(context.Context) []session.Prompt) (rigboard.Document, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.fail != nil {
		return rigboard.Document{}, r.fail
	}
	r.reads++
	return rigboard.Document{Rig: rig.Name, Rows: map[string]rigboard.Row{"tk-1": {ID: "tk-1", Signal: "Not scheduled"}}}, nil
}

// rigAPI answers the reads of the line saying when GitHub was last asked
// about gc-toolkit's pull requests: its pr-poll order every minute, and one
// pass that exited 0 at passAt. It lists each session waiting names waiting
// at its prompt, tmux-<session>, as GET /pending does, and answers 404 for
// that list when waiting is nil. A fail fails every read.
type rigAPI struct {
	passAt  time.Time
	waiting []string
	fail    error
}

func (a rigAPI) JSON(_ context.Context, out any, path string, _ url.Values) (bool, error) {
	if a.fail != nil {
		return false, a.fail
	}
	switch path {
	case "/orders/history":
		return true, json.Unmarshal([]byte(`{"entries":[{"created_at":"`+a.passAt.Format(time.RFC3339)+`","labels":["exec"]}]}`), out)
	case "/order/pr-poll:rig:gc-toolkit":
		return true, json.Unmarshal([]byte(`{"interval":"1m","enabled":true}`), out)
	case "/pending":
		if a.waiting == nil {
			return false, nil
		}
		items := []map[string]string{}
		for _, s := range a.waiting {
			items = append(items, map[string]string{"session_id": s, "request_id": "tmux-" + s, "kind": "approval"})
		}
		raw, err := json.Marshal(map[string]any{"items": items, "total": len(items)})
		if err != nil {
			return false, err
		}
		return true, json.Unmarshal(raw, out)
	}
	return false, nil
}

// rigNow is the instant the rig server's clock reads.
var rigNow = time.Date(2026, 11, 16, 17, 0, 0, 0, time.UTC)

func newRigServer(reads *rigReads) *Server {
	s := New(WithRigBoard(rigGC{}, rigAPI{passAt: rigNow.Add(-time.Minute)}, "", time.Minute))
	s.now = func() time.Time { return rigNow }
	s.rigBoard.read = reads.read
	return s
}

func get(t *testing.T, s *Server, path string) *httptest.ResponseRecorder {
	t.Helper()
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, httptest.NewRequest(http.MethodGet, path, nil))
	return rr
}

func TestRigBoardRoutes(t *testing.T) {
	reads := &rigReads{}
	s := newRigServer(reads)

	rr := get(t, s, "/helm/rigs")
	var rigs rigboard.Rigs
	if rr.Code != http.StatusOK || json.Unmarshal(rr.Body.Bytes(), &rigs) != nil || len(rigs.Rigs) != 1 || rigs.Rigs[0] != "gc-toolkit" {
		t.Fatalf("GET /helm/rigs = %d %s", rr.Code, rr.Body.String())
	}

	rr = get(t, s, "/helm/rigs/gc-toolkit")
	var resp rigboard.Response
	if rr.Code != http.StatusOK || json.Unmarshal(rr.Body.Bytes(), &resp) != nil {
		t.Fatalf("GET /helm/rigs/gc-toolkit = %d %s", rr.Code, rr.Body.String())
	}
	if resp.Board.Rig != "gc-toolkit" || resp.ReadAt == "" || resp.Board.Rows["tk-1"].Signal != "Not scheduled" {
		t.Errorf("document = %+v", resp)
	}
	want := rigboard.Asked{State: rigboard.AskedStateAsked, At: rigNow.Add(-time.Minute).Format(time.RFC3339)}
	if resp.Asked != want || resp.ReadAt != rigNow.Format(time.RFC3339) {
		t.Errorf("read at %s, asked %+v; want read at %s, asked %+v", resp.ReadAt, resp.Asked, rigNow.Format(time.RFC3339), want)
	}

	if rr := get(t, s, "/helm/rigs/nowhere"); rr.Code != http.StatusNotFound {
		t.Errorf("an unknown rig = %d, want 404", rr.Code)
	}
}

// TestRigBoardCaches holds the document's cache to its rule: served
// whole for its time to live, and gathered again once a write route succeeds.
func TestRigBoardCaches(t *testing.T) {
	reads := &rigReads{}
	s := newRigServer(reads)
	for range 3 {
		if rr := get(t, s, "/helm/rigs/gc-toolkit"); rr.Code != http.StatusOK {
			t.Fatalf("status %d", rr.Code)
		}
	}
	if reads.reads != 1 {
		t.Fatalf("three reads gathered %d times, want once", reads.reads)
	}
	s.invalidate()
	get(t, s, "/helm/rigs/gc-toolkit")
	if reads.reads != 2 {
		t.Fatalf("a read after a write gathered %d times in all, want twice", reads.reads)
	}
	s.now = func() time.Time { return rigNow.Add(2 * time.Minute) }
	get(t, s, "/helm/rigs/gc-toolkit")
	if reads.reads != 3 {
		t.Fatalf("a read past the time to live gathered %d times in all, want three", reads.reads)
	}
}

// TestRigBoardSaysAFailedRead holds a failed read to an error, never a
// document drawn from nothing.
func TestRigBoardSaysAFailedRead(t *testing.T) {
	s := newRigServer(&rigReads{fail: errors.New("the store did not answer")})
	rr := get(t, s, "/helm/rigs/gc-toolkit")
	if rr.Code != http.StatusBadGateway || !strings.Contains(rr.Body.String(), "the store did not answer") {
		t.Fatalf("a failed read = %d %s, want 502 naming the failure", rr.Code, rr.Body.String())
	}
	if strings.Contains(rr.Body.String(), `"board"`) {
		t.Errorf("a failed read carried a document: %s", rr.Body.String())
	}
}

// TestRigBoardServesTheDocumentWhenTheLineFails holds a failed read of when
// GitHub was last asked to the line alone: the document is served, and the
// line says why it could not be read.
func TestRigBoardServesTheDocumentWhenTheLineFails(t *testing.T) {
	s := newRigServer(&rigReads{})
	s.rigBoard.api = rigAPI{fail: errors.New("GET /orders/history: status 503: cache not live")}
	rr := get(t, s, "/helm/rigs/gc-toolkit")
	var resp rigboard.Response
	if rr.Code != http.StatusOK || json.Unmarshal(rr.Body.Bytes(), &resp) != nil || resp.Board.Rig != "gc-toolkit" {
		t.Fatalf("GET /helm/rigs/gc-toolkit = %d %s, want the document", rr.Code, rr.Body.String())
	}
	if resp.Asked.State != rigboard.AskedStateUnread || !strings.Contains(resp.Asked.Error, "cache not live") {
		t.Errorf("asked = %+v, want unread naming the failure", resp.Asked)
	}
}

func TestRigBoardOff(t *testing.T) {
	s := New()
	if rr := get(t, s, "/helm/rigs/gc-toolkit"); rr.Code != http.StatusServiceUnavailable {
		t.Errorf("without the rig board = %d, want 503", rr.Code)
	}
}

// A rig's read is handed the stuck prompts, read through the supervisor's list
// of the prompts sessions wait at and the prompt alert's ledger under the
// city's root. A read of them that fails hands the read none, and the rig's
// document is served all the same.
func TestRigBoardHandsTheReadTheStuckPrompts(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "gctk", "session", "testdata", "stuck-ledger.json"))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err := os.MkdirAll(arm.PackDir(root), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(arm.PackDir(root), session.AlertLedgerFile), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct {
		api      rigAPI
		sessions []string
	}{
		"Gas City lists s-w waiting":     {api: rigAPI{passAt: rigNow, waiting: []string{"s-w"}}, sessions: []string{"s-w"}},
		"the list answers 404":           {api: rigAPI{passAt: rigNow}},
		"Gas City lists no one":          {api: rigAPI{passAt: rigNow, waiting: []string{}}},
		"the supervisor does not answer": {api: rigAPI{fail: errors.New("GET /pending: status 503")}},
	} {
		var handed []session.Prompt
		s := New(WithRigBoard(rigGC{}, c.api, root, time.Minute))
		s.now = func() time.Time { return rigNow }
		s.rigBoard.read = func(ctx context.Context, rig rigboard.Rig, stuck func(context.Context) []session.Prompt) (rigboard.Document, error) {
			handed = stuck(ctx)
			return rigboard.Document{Rig: rig.Name}, nil
		}
		if rr := get(t, s, "/helm/rigs/gc-toolkit"); rr.Code != http.StatusOK {
			t.Errorf("%s: status %d", name, rr.Code)
		}
		var sessions []string
		for _, p := range handed {
			sessions = append(sessions, p.Session)
		}
		if !slices.Equal(sessions, c.sessions) {
			t.Errorf("%s: the read was handed %+v, want the prompts of %v", name, handed, c.sessions)
		}
	}
}
