package cli

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/tmux"
	tmuxfake "github.com/zookanalytics/gc-toolkit/services/gctk/internal/tmux/fake"
)

// waitingStub answers the reads `gctk session waiting-on` makes, from files
// recorded from a city (testdata/waiting-on): the store gc resolves here, the
// city's rigs, which name that store's rig, the beads assigned to the sitting's
// alias, and the beads read by id, filtered to the ids asked for as bd filters
// them. It logs each call, and prints the notice gc prints on stderr when it
// answers from a rig's store.
const waitingStub = `#!/bin/sh
printf '%s\n' "$*" >> "$STUB_LOG"
case "$1 $2" in "bd --rig="*|"bd --city="*) shift 2; set -- bd "$@" ;; esac
case "$1 $2" in
"rig list") cat "$STUB_RIGS" ;;
"bd where")
  [ -n "$STUB_WHERE" ] || { echo "gc bd: this directory is in no rig and the city has no store" >&2; exit 1; }
  cat "$STUB_WHERE" ;;
"bd list")
  echo 'gc bd: answering from the rig "gc-toolkit" store' >&2
  ids=""
  while [ $# -gt 0 ]; do case "$1" in --id) ids="$2"; shift ;; esac; shift; done
  if [ -n "$ids" ]; then
    jq --arg ids "$ids" '[.[] | select(.id as $i | $ids | split(",") | index($i))]' "$STUB_BYID"
  else
    [ -z "$STUB_SLOW" ] || sleep "$STUB_SLOW"
    cat "$STUB_HELD"
  fi ;;
*) echo "stub gc: no answer for $*" >&2; exit 2 ;;
esac
`

// waitingCity is a stub gc on PATH answering from the recorded files named,
// relative to testdata/waiting-on, and the file its calls go to.
func waitingCity(t *testing.T, where, held, byID string) (log string) {
	t.Helper()
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "gc"), []byte(waitingStub), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	log = filepath.Join(bin, "calls")
	t.Setenv("STUB_LOG", log)
	recorded := func(name string) string {
		if name == "" {
			return ""
		}
		p, err := filepath.Abs(filepath.Join("testdata", "waiting-on", name))
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	t.Setenv("STUB_WHERE", recorded(where))
	t.Setenv("STUB_RIGS", recorded("rig-list.json"))
	t.Setenv("STUB_HELD", recorded(held))
	t.Setenv("STUB_BYID", recorded(byID))
	t.Setenv("STUB_SLOW", "")
	return log
}

func stubCalls(t *testing.T, log string) []string {
	t.Helper()
	raw, err := os.ReadFile(log)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(raw)), "\n")
}

const recordedAlias = "gc-toolkit/gc-toolkit.tk-c1"

// sitEnv is the environment of a sitting's Stop hook: its alias, and the tmux
// server and pane it runs in.
func sitEnv(alias string) func(string) string {
	env := map[string]string{"GC_ALIAS": alias, "TMUX": "/private/tmp/tmux-501/default,4242,0", "TMUX_PANE": "%7"}
	return func(k string) string { return env[k] }
}

func openHere(ctx context.Context) (*ledger.Ledger, error) { return ledger.OpenContext(ctx, "") }

// A sitting's mark reads the conversation its alias holds in the store gc
// resolves where it runs, and sets the option to who it waits on, from the
// rows a city's store gave for a conversation its sitting held, the same row
// after the stay's writes, the hand-back it stayed with among them, the same
// row after a hand-back recorded since, and once the stay's gate closed. Every
// list it reads names that store's rig, which the city's rigs name.
func TestSessionWaitingOnRecordedConversation(t *testing.T) {
	for name, tc := range map[string]struct {
		held, byID string
		before     map[string]string
		want       string
		out        string
		lists      int
	}{
		"held": {"held.json", "gates-staying.json", nil, "operator",
			"@waiting_on operator: conversation tk-c1 under gc-toolkit/gc-toolkit.tk-c1\n", 1},
		"staying": {"staying.json", "gates-staying.json", map[string]string{"@waiting_on": "operator"}, "work",
			"@waiting_on work: conversation tk-c1 under gc-toolkit/gc-toolkit.tk-c1\n", 2},
		"staying, with a hand-back recorded since its stay's own": {"handed-back.json", "gates-staying.json",
			map[string]string{"@waiting_on": "work"}, "operator",
			"@waiting_on operator: conversation tk-c1 under gc-toolkit/gc-toolkit.tk-c1\n", 2},
		"its stay's work back": {"staying.json", "gates-returned.json", map[string]string{"@waiting_on": "work"}, "",
			"@waiting_on removed: conversation tk-c1 under gc-toolkit/gc-toolkit.tk-c1 reads neither\n", 2},
		"none held": {"none.json", "", map[string]string{"@waiting_on": "operator"}, "",
			"@waiting_on removed: no conversation reads as held by gc-toolkit/gc-toolkit.tk-c1\n", 1},
	} {
		t.Run(name, func(t *testing.T) {
			log := waitingCity(t, "where.json", tc.held, tc.byID)
			sess := tmuxfake.New(tc.before)
			var out, errb bytes.Buffer
			code := sessionWaitingOn(sitEnv(recordedAlias), openHere, func(func(string) string) (tmux.Session, bool) { return sess, true }, &out, &errb)
			if code != 0 || out.String() != tc.out || errb.Len() != 0 {
				t.Errorf("exit %d, stdout %q, stderr %q; want 0, %q, nothing", code, out.String(), errb.String(), tc.out)
			}
			if got, _ := sess.Option("@waiting_on"); got != tc.want {
				t.Errorf("@waiting_on reads %q, want %q", got, tc.want)
			}
			got := stubCalls(t, log)
			if len(got) != 2+tc.lists || got[0] != "bd where --json" || got[1] != "rig list --json" {
				t.Fatalf("the calls were %q, want bd where --json, rig list --json and then %d list reads", got, tc.lists)
			}
			for _, c := range got[2:] {
				if !strings.HasPrefix(c, "bd --rig=gc-toolkit list ") {
					t.Errorf("a read named no store, or another one: %q", c)
				}
			}
		})
	}
}

// One sitting's turns, as the verb marks them from the recorded rows: it holds
// its conversation, stays, records a hand-back since the one it stayed with,
// and then restarts, which gives it a fresh tmux session, and the next turn
// ends. The restarted session reads the operator, as the one before it did, and
// so does the turn after it.
func TestSessionWaitingOnAcrossARestart(t *testing.T) {
	sess := tmuxfake.New(nil)
	own := func(func(string) string) (tmux.Session, bool) { return sess, true }
	for _, turn := range []struct {
		name, held string
		restart    bool
		want       string
	}{
		{"held", "held.json", false, "operator"},
		{"staying", "staying.json", false, "work"},
		{"a hand-back since its stay's own", "handed-back.json", false, "operator"},
		{"the same record after a restart", "handed-back.json", true, "operator"},
		{"the turn after the restart", "handed-back.json", false, "operator"},
	} {
		waitingCity(t, "where.json", turn.held, "gates-staying.json")
		if turn.restart {
			sess = tmuxfake.New(nil)
		}
		var out, errb bytes.Buffer
		if code := sessionWaitingOn(sitEnv(recordedAlias), openHere, own, &out, &errb); code != 0 || errb.Len() != 0 {
			t.Fatalf("%s: exit %d, stdout %q, stderr %q; want 0 and nothing on stderr", turn.name, code, out.String(), errb.String())
		}
		if got, _ := sess.Option("@waiting_on"); got != turn.want {
			t.Errorf("%s: @waiting_on reads %q, want %q", turn.name, got, turn.want)
		}
	}
}

// A read that fails, or does not answer within the bound, removes the option
// and says why on stderr, and the mark exits 0: the hook that runs it has no
// one to tell.
func TestSessionWaitingOnUnreadStore(t *testing.T) {
	t.Run("no store", func(t *testing.T) {
		waitingCity(t, "", "held.json", "")
		sess := tmuxfake.New(map[string]string{"@waiting_on": "work"})
		var out, errb bytes.Buffer
		code := sessionWaitingOn(sitEnv(recordedAlias), openHere, func(func(string) string) (tmux.Session, bool) { return sess, true }, &out, &errb)
		if _, held := sess.Option("@waiting_on"); code != 0 || held || !strings.Contains(errb.String(), "what gc-toolkit/gc-toolkit.tk-c1 holds did not read: ") ||
			out.String() != unreadOut {
			t.Errorf("exit %d, option held %v, stdout %q, stderr %q; want 0, removed, %q, and the read's error", code, held, out.String(), errb.String(), unreadOut)
		}
	})
	t.Run("too slow", func(t *testing.T) {
		waitingCity(t, "where.json", "held.json", "")
		t.Setenv("STUB_SLOW", "20")
		saved := waitingOnBound
		waitingOnBound = 300 * time.Millisecond
		t.Cleanup(func() { waitingOnBound = saved })
		sess := tmuxfake.New(map[string]string{"@waiting_on": "operator"})
		var out, errb bytes.Buffer
		start := time.Now()
		code := sessionWaitingOn(sitEnv(recordedAlias), openHere, func(func(string) string) (tmux.Session, bool) { return sess, true }, &out, &errb)
		if took := time.Since(start); took > 10*time.Second {
			t.Errorf("the mark took %s against a store that never answers", took)
		}
		if _, held := sess.Option("@waiting_on"); code != 0 || held || !strings.Contains(errb.String(), "did not read") || out.String() != unreadOut {
			t.Errorf("exit %d, option held %v, stdout %q, stderr %q; want 0, removed, %q, and the read's error", code, held, out.String(), errb.String(), unreadOut)
		}
	})
}

// unreadOut is what the mark prints once it has removed the option for a read
// that failed.
const unreadOut = "@waiting_on removed: what gc-toolkit/gc-toolkit.tk-c1 holds did not read\n"

// A process that is no sitting's, with no alias or outside tmux, reads nothing
// and writes nothing, and a write that fails is exit 1.
func TestSessionWaitingOnOutsideASitting(t *testing.T) {
	for name, env := range map[string]map[string]string{
		"no alias":     {"TMUX": "/private/tmp/tmux-501/default,4242,0", "TMUX_PANE": "%7"},
		"outside tmux": {"GC_ALIAS": recordedAlias},
		"no pane":      {"GC_ALIAS": recordedAlias, "TMUX": "/private/tmp/tmux-501/default,4242,0"},
	} {
		log := waitingCity(t, "where.json", "held.json", "")
		var out, errb bytes.Buffer
		code := sessionWaitingOn(func(k string) string { return env[k] }, openHere, tmux.Own, &out, &errb)
		if code != 0 || out.Len() != 0 || errb.Len() != 0 || stubCalls(t, log) != nil {
			t.Errorf("%s: exit %d, stdout %q, stderr %q, calls %q; want 0 and nothing", name, code, out.String(), errb.String(), stubCalls(t, log))
		}
	}

	waitingCity(t, "where.json", "held.json", "")
	sess := tmuxfake.New(nil)
	sess.Err = errors.New("tmux set-option -t %7 @waiting_on operator failed: no server running on /private/tmp/tmux-501/default")
	var out, errb bytes.Buffer
	code := sessionWaitingOn(sitEnv(recordedAlias), openHere, func(func(string) string) (tmux.Session, bool) { return sess, true }, &out, &errb)
	if code != 1 || out.Len() != 0 || !strings.Contains(errb.String(), "no server running") {
		t.Errorf("a write that fails: exit %d, stdout %q, stderr %q; want 1, nothing, and the write's error", code, out.String(), errb.String())
	}
}

// The verb is the session group's, and a process outside a sitting runs it to
// nothing.
func TestSessionWaitingOnVerb(t *testing.T) {
	log := waitingCity(t, "where.json", "held.json", "")
	t.Setenv("GC_ALIAS", "")
	var out, errb bytes.Buffer
	if code := Run([]string{"session", "waiting-on"}, "", &out, &errb); code != 0 || out.Len() != 0 || errb.Len() != 0 || stubCalls(t, log) != nil {
		t.Errorf("exit %d, stdout %q, stderr %q, calls %q; want 0 and nothing", code, out.String(), errb.String(), stubCalls(t, log))
	}
	if code := Run([]string{"session", "waiting-on", "extra"}, "", &out, &errb); code != 2 {
		t.Errorf("an argument: exit %d, want 2", code)
	}
}
