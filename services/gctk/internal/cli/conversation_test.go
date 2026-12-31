package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// handbackStub answers gc as the store adapter calls it: `gc rig list --json`
// names one rig, gc-toolkit, at $STUB_DIR, in gc's shape (stubRigs), and
// `gc bd where --json <id>` names its store. `gc bd --rig=<name> list` answers
// from the rows in $STUB_DIR/rows.json for the ids --id names, and each
// `gc bd --rig=<name> update` appends its arguments to $STUB_DIR/updates, each
// ended by a NUL, an update ended by a blank one, and applies its
// --set-metadata pairs to the rows. A call that names a store any other way has
// no answer. $STUB_LIST_FAIL fails every list and $STUB_UPDATE_FAIL every
// update. Each call is logged to $STUB_DIR/log.
const handbackStub = `#!/bin/sh
echo "$*" >> "$STUB_DIR/log"
if [ "$1 $2" = "rig list" ]; then
  printf '{"_cache_age_s":0,"city_name":"city","city_path":"/city","ok":true,"rigs":[{"name":"gc-toolkit","path":"%s","prefix":"tk","hq":false,"suspended":false,"running":true,"beads":"initialized"}]}\n' "$STUB_DIR"
  exit 0
fi
[ "$1" = bd ] || { echo "unexpected call: gc $*" >&2; exit 1; }
shift
case "$1" in --rig=*|--city=*) shift ;; esac
case "$1" in
  where) printf '{"path":"%s/.beads","prefix":"tk"}' "$STUB_DIR" ;;
  list)
    [ -z "$STUB_LIST_FAIL" ] || { echo "simulated list failure" >&2; exit 1; }
    ids=""
    while [ $# -gt 0 ]; do case "$1" in --id) ids="$2"; shift 2 ;; --id=*) ids="${1#--id=}"; shift ;; *) shift ;; esac; done
    jq -c --arg ids "$ids" '[.[] | select(.id as $i | $ids | split(",") | index($i))]' "$STUB_DIR/rows.json" ;;
  update)
    [ -z "$STUB_UPDATE_FAIL" ] || { echo "simulated update failure" >&2; exit 1; }
    shift
    id="$1"
    { for a in "$@"; do printf '%s\0' "$a"; done; printf '\0'; } >> "$STUB_DIR/updates"
    while [ $# -gt 0 ]; do
      case "$1" in
        --set-metadata) kv="$2"; shift 2
          jq --arg id "$id" --arg k "${kv%%=*}" --arg v "${kv#*=}" \
            'map(if .id == $id then .metadata[$k] = $v else . end)' "$STUB_DIR/rows.json" > "$STUB_DIR/rows.tmp" \
            && mv "$STUB_DIR/rows.tmp" "$STUB_DIR/rows.json" ;;
        *) shift ;;
      esac
    done ;;
  *) echo "unexpected call: gc bd $*" >&2; exit 1 ;;
esac
`

// The rows are in the shape `gc bd list --json` prints a conversation and its
// stay's gate: the conversation's edges carry the far bead's id and the edge's
// type, and its keys sit in metadata.
const (
	handbackConversation = `{"id":"tk-c","title":"talk it through","issue_type":"task","status":"open",` +
		`"assignee":"gc-toolkit/gc-toolkit.tk-c","created_at":"2026-12-30T10:00:00Z","dependencies":[` +
		`{"issue_id":"tk-c","depends_on_id":"tk-s","type":"tracks","created_at":"2026-12-30T10:00:00Z","created_by":"controller","metadata":"{}"},` +
		`{"issue_id":"tk-c","depends_on_id":"tk-g","type":"blocks","created_at":"2026-12-30T10:05:00Z","created_by":"controller","metadata":"{}"}],` +
		`"metadata":{}}`
	handbackGate = `{"id":"tk-g","title":"back when tk-w needs your review","issue_type":"gate","status":"open",` +
		`"await_type":"gctk:needs-review","await_id":"tk-w","created_at":"2026-12-30T10:05:00Z","metadata":{}}`
	handbackWork = `{"id":"tk-w","title":"the work it sent","issue_type":"task","status":"open","created_at":"2026-12-30T10:04:00Z","metadata":{}}`
)

// stubHandback puts the stub first on PATH over rows, with no scripts
// directory, and returns the stub's directory.
func stubHandback(t *testing.T, rows ...string) string {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "gc"), []byte(handbackStub), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "rows.json"), []byte("["+strings.Join(rows, ",")+"]"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("STUB_DIR", dir)
	t.Setenv("STUB_LIST_FAIL", "")
	t.Setenv("STUB_UPDATE_FAIL", "")
	t.Setenv("GCTK_SCRIPTS_DIR", "")
	t.Setenv("GC_NO_API", "1")
	return dir
}

// runHandback runs the verb with stdin, a file the test writes, as its input.
func runHandback(t *testing.T, stdin string, args ...string) (string, string, int) {
	t.Helper()
	in := filepath.Join(t.TempDir(), "stdin")
	if err := os.WriteFile(in, []byte(stdin), 0o644); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(in)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	old := os.Stdin
	os.Stdin = f
	defer func() { os.Stdin = old }()
	var out, errb bytes.Buffer
	code := Run(append([]string{"conversation", "handback"}, args...), "test", &out, &errb)
	return out.String(), errb.String(), code
}

// updates is each update the stub took, as its arguments.
func updates(t *testing.T, dir string) [][]string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, "updates"))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	var out [][]string
	for _, u := range strings.Split(strings.TrimSuffix(string(raw), "\x00\x00"), "\x00\x00") {
		out = append(out, strings.Split(u, "\x00"))
	}
	return out
}

var stamp = regexp.MustCompile(`^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\dZ$`)

// A hand-back read from stdin is recorded in one update, the text with its
// trailing newlines gone, as a shell's $(cat) reads it, and its time. The read
// that follows prints it back.
func TestConversationHandbackRecordsAndPrints(t *testing.T) {
	dir := stubHandback(t, handbackConversation, handbackGate, handbackWork)
	out, errb, code := runHandback(t, "**Back.** The work is in.\n\nDecide: merge?\n\n", "tk-c", "--file", "-")
	if code != 0 || !strings.HasPrefix(out, "gctk conversation handback: recorded on tk-c at ") {
		t.Fatalf("exit %d, printed %q, said %q", code, out, errb)
	}
	u := updates(t, dir)
	if len(u) != 1 || u[0][0] != "tk-c" || !slices.Contains(u[0], "gc.handback=**Back.** The work is in.\n\nDecide: merge?") {
		t.Fatalf("updates = %q, want one on tk-c carrying the text whole", u)
	}
	at := strings.TrimPrefix(strings.TrimSpace(out), "gctk conversation handback: recorded on tk-c at ")
	if !stamp.MatchString(at) || !slices.Contains(u[0], "gc.handback_at="+at) {
		t.Errorf("the update %q carries no time %q, or it is not RFC 3339 UTC to the second", u[0], at)
	}
	if slices.ContainsFunc(u[0], func(a string) bool { return strings.HasPrefix(a, "gc.stay_handback=") }) {
		t.Errorf("a hand-back without --stay marked a stay: %q", u[0])
	}
	out, errb, code = runHandback(t, "", "tk-c", "tk-w")
	if code != 0 {
		t.Fatalf("the read exited %d: %s", code, errb)
	}
	var lines []handbackLine
	for _, l := range strings.Split(strings.TrimSuffix(out, "\n"), "\n") {
		var h handbackLine
		if err := json.Unmarshal([]byte(l), &h); err != nil {
			t.Fatalf("the read printed %q, which is no JSON line: %v", l, err)
		}
		lines = append(lines, h)
	}
	want := []handbackLine{{Conversation: "tk-c", Text: "**Back.** The work is in.\n\nDecide: merge?", At: at}, {Conversation: "tk-w"}}
	if !slices.Equal(lines, want) {
		t.Errorf("the read printed %+v, want %+v", lines, want)
	}
}

// With --stay, the update that records the hand-back marks the stay's gate with
// the hand-back's time.
func TestConversationHandbackMarksTheStay(t *testing.T) {
	dir := stubHandback(t, handbackConversation, handbackGate, handbackWork)
	f := filepath.Join(t.TempDir(), "handback.md")
	if err := os.WriteFile(f, []byte("Staying for tk-w."), 0o644); err != nil {
		t.Fatal(err)
	}
	out, errb, code := runHandback(t, "", "tk-c", "--file", f, "--stay")
	if code != 0 || !strings.Contains(out, "as the hand-back its stay on tk-g began with") {
		t.Fatalf("exit %d, printed %q, said %q", code, out, errb)
	}
	u := updates(t, dir)
	if len(u) != 1 {
		t.Fatalf("updates = %q, want one", u)
	}
	var at string
	for _, a := range u[0] {
		if v, ok := strings.CutPrefix(a, "gc.handback_at="); ok {
			at = v
		}
	}
	if !slices.Contains(u[0], `gc.stay_handback={"gate":"tk-g","at":"`+at+`"}`) {
		t.Errorf("the update %q carries no mark on tk-g at %q", u[0], at)
	}
}

// A call the verb refuses writes nothing and exits 2; a store that does not
// answer exits 4.
func TestConversationHandbackRefusesAndFails(t *testing.T) {
	for _, c := range []struct {
		name  string
		rows  []string
		stdin string
		args  []string
		env   string
		code  int
		says  string
	}{
		{"no words", []string{handbackConversation}, " \n", []string{"tk-c", "--file", "-"}, "", 2, "no words"},
		{"--stay with no --file", []string{handbackConversation}, "", []string{"tk-c", "--stay"}, "", 2, "needs --file"},
		{"two conversations to record on", []string{handbackConversation}, "x", []string{"tk-c", "tk-w", "--file", "-"}, "", 2, "one conversation"},
		{"a bead that is no conversation", []string{handbackWork}, "x", []string{"tk-w", "--file", "-"}, "", 2, "no conversation"},
		{"a stay with no stay gate", []string{handbackConversation, handbackWork}, "x", []string{"tk-c", "--file", "-", "--stay"}, "", 2,
			"waits on no open gctk:needs-review gate"},
		{"a bead the store does not hold", nil, "x", []string{"tk-c", "--file", "-"}, "", 4, "holds no tk-c"},
		{"a store that does not answer", []string{handbackConversation}, "x", []string{"tk-c", "--file", "-"}, "STUB_LIST_FAIL", 4, "did not read"},
		{"a store that refuses the write", []string{handbackConversation}, "x", []string{"tk-c", "--file", "-"}, "STUB_UPDATE_FAIL", 4, "Re-run it"},
		{"a read of a bead the store does not hold", nil, "", []string{"tk-c"}, "", 4, "holds no tk-c"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := stubHandback(t, c.rows...)
			if c.env != "" {
				t.Setenv(c.env, "1")
			}
			out, errb, code := runHandback(t, c.stdin, c.args...)
			if code != c.code || !strings.Contains(errb, c.says) {
				t.Errorf("exit %d, said %q; want %d saying %q", code, errb, c.code, c.says)
			}
			if out != "" {
				t.Errorf("printed %q, want nothing", out)
			}
			if c.env != "STUB_UPDATE_FAIL" {
				if u := updates(t, dir); len(u) != 0 {
					t.Errorf("wrote %q, want nothing", u)
				}
			}
		})
	}
}
