package mail

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
)

// recordedCity puts on PATH a gc that answers each read a pass makes with gc's
// own answer from testdata/no-session, logs each call's arguments as one line,
// and fails a call it holds no answer for. The answers were recorded from a
// city on 2026-12-14, cut to the sessions and agents a pass here reads, with
// paths, titles and message text replaced. In them the mayor, a configured
// named session, has no session, and its mailbox holds a message the mechanik
// sent it without --notify. A nudge to the mayor's address exits 0, and when
// opens is set it also does what Gas City's nudge to that address does: it
// opens the mayor's session, which the session list and the session's own
// mailbox then answer for (session-list-opened.json and
// inbox-mayor-session.json, the row as Gas City's deferred create leaves it,
// in start-pending).
func recordedCity(t *testing.T, opens bool) (calls func() []string) {
	t.Helper()
	data, err := filepath.Abs(filepath.Join("testdata", "no-session"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	log, opened := filepath.Join(dir, "calls"), filepath.Join(dir, "opened")
	open := ""
	if opens {
		open = ": > '" + opened + "'"
	}
	script := `#!/bin/sh
printf '%s\n' "$*" >> '` + log + `'
d='` + data + `'
list="$d/session-list.json"
[ -f '` + opened + `' ] && list="$d/session-list-opened.json"
case "$*" in
"session list --json") cat "$list" ;;
"config show --json") cat "$d/config-show.json" ;;
"agent list --json") cat "$d/agent-list.json" ;;
"mail inbox gc-toolkit.mayor --json") cat "$d/inbox-mayor.json" ;;
"mail inbox hq-wisp-k2m8vd --json") cat "$d/inbox-mayor-session.json" ;;
"mail inbox hq-wisp-3v6mq2 --json") cat "$d/inbox-witness.json" ;;
"nudge status gc-toolkit.mayor --json") cat "$d/nudge-status-mayor.json" ;;
"session nudge --delivery wait-idle gc-toolkit.mayor "*) ` + open + ` ;;
*) echo "gc: no recorded answer for: $*" >&2; exit 1 ;;
esac
`
	if err := os.WriteFile(filepath.Join(dir, "gc"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return func() []string {
		raw, _ := os.ReadFile(log)
		return strings.Split(strings.TrimSpace(string(raw)), "\n")
	}
}

// recordedNudges is each nudge among calls.
func recordedNudges(calls []string) []string {
	var out []string
	for _, c := range calls {
		if strings.HasPrefix(c, "session nudge ") {
			out = append(out, c)
		}
	}
	return out
}

// A listed agent's configured named session with no row in the session list
// gets one turn for the mail at its address, and the nudge to its address is
// what opens its session. The witness, listed too, has its session and is
// read by its id, and the mechanik, off the list, is not read. A second pass
// while the mail stays unread requests no second turn, whether it finds the
// session the nudge opened or, before that, still finds none.
func TestANamedSessionWithNoSessionGetsATurnForItsMail(t *testing.T) {
	for _, opens := range []bool{true, false} {
		calls := recordedCity(t, opens)
		state := t.TempDir()
		n := &Notify{City: gascity.New(), Agents: []string{"mayor", "witness"}, State: state, Now: func() time.Time { return t0 }}
		out := n.Run(context.Background())
		if len(out.Failures) != 0 {
			t.Fatalf("opens %v: failures %q, calls %q", opens, out.Failures, calls())
		}
		want := "session nudge --delivery wait-idle gc-toolkit.mayor You have mail from gc-toolkit.mechanik"
		if got := recordedNudges(calls()); !slices.Equal(got, []string{want}) {
			t.Fatalf("opens %v: nudges %q, want %q", opens, got, want)
		}
		if len(out.Record.Woken) != 1 || out.Record.Woken[0].Session != "gc-toolkit.mayor" || out.Record.Woken[0].Agent != "gc-toolkit.mayor" ||
			!slices.Equal(out.Record.Woken[0].Messages, []string{"hq-wisp-etlkll"}) || !slices.Equal(out.Record.Woken[0].From, []string{"gc-toolkit.mechanik"}) {
			t.Errorf("opens %v: record %+v", opens, out.Record)
		}
		if e := notified(t, state)["hq-wisp-etlkll"]; e.Session != "gc-toolkit.mayor" || !e.At.Equal(t0) {
			t.Errorf("opens %v: the ledger holds %+v for the message", opens, e)
		}
		for _, read := range []string{"mail inbox hq-wisp-3v6mq2 --json", "nudge status gc-toolkit.mayor --json"} {
			if !slices.Contains(calls(), read) {
				t.Errorf("opens %v: the pass did not run %q: %q", opens, read, calls())
			}
		}
		if slices.Contains(calls(), "mail inbox hq-0kl2y --json") {
			t.Errorf("opens %v: the mechanik's mail was read", opens)
		}

		first := len(calls())
		out = n.Run(context.Background())
		if len(out.Failures) != 0 || len(out.Record.Woken) != 0 || len(recordedNudges(calls())) != 1 {
			t.Errorf("opens %v: the second pass nudged %q, record %+v, failures %q", opens, recordedNudges(calls()), out.Record, out.Failures)
		}
		read := "mail inbox gc-toolkit.mayor --json"
		if opens {
			read = "mail inbox hq-wisp-k2m8vd --json"
		}
		if second := calls()[first:]; !slices.Contains(second, read) {
			t.Errorf("opens %v: the second pass did not read the mayor's mail with %q: %q", opens, read, second)
		}
		if !notified(t, state).has("hq-wisp-etlkll") {
			t.Errorf("opens %v: the second pass let go of the unread message: %+v", opens, notified(t, state))
		}
	}
}
