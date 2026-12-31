package cli

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// titleGCStub answers the session calls `gctk session title` makes and hands
// every other call, the store reads among them, to the compiled fake gc that
// $TITLE_FAKE_GC names. `session rename` prints $STUB_RENAME_OUT and exits
// $STUB_RENAME_RC, and `session submit` prints $STUB_SUBMIT_OUT and exits
// $STUB_SUBMIT_RC. Every call's arguments go to $STUB_LOG, one call per line
// with each argument followed by "|", so a title with spaces reads back whole.
const titleGCStub = `#!/bin/sh
{ printf 'gc|'; for a in "$@"; do printf '%s|' "$a"; done; echo; } >> "$STUB_LOG"
case "$1 $2" in
  "session rename")
    printf '%s\n' "$STUB_RENAME_OUT"
    [ -z "$STUB_RENAME_ERR" ] || printf '%s\n' "$STUB_RENAME_ERR" >&2
    exit "${STUB_RENAME_RC:-0}" ;;
  "session submit")
    printf '%s\n' "$STUB_SUBMIT_OUT"
    [ -z "$STUB_SUBMIT_ERR" ] || printf '%s\n' "$STUB_SUBMIT_ERR" >&2
    exit "${STUB_SUBMIT_RC:-0}" ;;
esac
exec "$TITLE_FAKE_GC" "$@"
`

// titleTmuxStub logs a call like titleGCStub and fails it, so a read of the
// session's pane would show in the log rather than reach a real tmux server.
const titleTmuxStub = `#!/bin/sh
{ printf 'tmux|'; for a in "$@"; do printf '%s|' "$a"; done; echo; } >> "$STUB_LOG"
exit 1
`

// sessionRow is a session's bead as gc bd list prints it, in the city's own
// store, with the metadata meta, a JSON object.
func sessionRow(id, meta string) string {
	return `{"id":"` + id + `","title":"gc-toolkit/gc-toolkit.converse-1","status":"open","priority":2,"issue_type":"session",` +
		`"created_at":"2026-12-31T10:15:22Z","created_by":"gascity","labels":["gc:session"],"metadata":` + meta + `}`
}

// renameFamilies are the session beads' metadata of the families whose
// /rename gctk knows. Each takes the same call.
var renameFamilies = []struct{ name, meta string }{
	{"claude", `{"provider":"claude","session_name":"gc-toolkit__converse-hq-s1"}`},
	{"codex", `{"provider":"codex","session_name":"gc-toolkit__converse-hq-s1"}`},
}

// titleSubjects are the beads a title can be about, in the store of the rig
// gc-toolkit, each as gc bd list prints it. A record holds its pull request's
// number as a JSON number or as a string, as its writer stored it.
var titleSubjects = []string{
	`{"id":"tk-a8k8dpw","title":"show the PR on the tab","status":"blocked","priority":2,"issue_type":"task","created_at":"2026-11-06T15:00:00Z",` +
		`"metadata":{"merge_result":"pull_request_pending","pr_number":1409,"pr_url":"https://github.com/acme/widgets/pull/1409","pr_repo":"acme/widgets"}}`,
	`{"id":"tk-str","title":"a PR its writer stored as a string","status":"open","priority":2,"issue_type":"task","created_at":"2026-09-01T10:00:00Z",` +
		`"metadata":{"pr_number":"697","pr_url":"https://github.com/acme/widgets/pull/697"}}`,
	`{"id":"tk-merged","title":"a PR that merged","status":"closed","priority":2,"issue_type":"task","created_at":"2026-12-30T09:00:00Z","closed_at":"2026-12-30T21:55:47Z",` +
		`"metadata":{"merge_result":"mr_merged","pr_number":1914,"pr_url":"https://github.com/acme/widgets/pull/1914"}}`,
	`{"id":"tk-nopr","title":"work with no PR yet","status":"open","priority":2,"issue_type":"task","created_at":"2026-12-31T01:41:00Z"}`,
	`{"id":"tk-badpr","title":"a PR named by its link","status":"open","priority":2,"issue_type":"task","created_at":"2026-12-31T02:00:00Z",` +
		`"metadata":{"pr_number":"#41"}}`,
}

type titleRig struct {
	t         *testing.T
	log, city string
}

// titleFakeGC builds the compiled fake gc for a test and its subtests.
func titleFakeGC(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "fakegc")
	if out, err := exec.Command("go", "build", "-o", bin, "../gcbd/fakegc").CombinedOutput(); err != nil {
		t.Fatalf("the fake gc did not build: %v\n%s", err, out)
	}
	return bin
}

// newTitleRig is a scratch city, with the stubs first on PATH and the fake gc
// fakeGC serving its stores: the city's own store, whose prefix is hq, holding
// the session's bead, and the store of the rig gc-toolkit, whose prefix is tk,
// holding titleSubjects. The defaults are a Claude session hq-s1, a rename that
// succeeds, a submit that queues as gc reports it for a running session, and a
// caller whose own session is hq-s1.
func newTitleRig(t *testing.T, fakeGC string) *titleRig {
	t.Helper()
	for _, kv := range os.Environ() {
		if name, _, _ := strings.Cut(kv, "="); strings.HasPrefix(name, "GC_") || strings.HasPrefix(name, "BEADS_") || strings.HasPrefix(name, "STUB_") {
			t.Setenv(name, "")
			if err := os.Unsetenv(name); err != nil {
				t.Fatal(err)
			}
		}
	}
	dir := t.TempDir()
	bin, city, rig := filepath.Join(dir, "bin"), filepath.Join(dir, "city"), filepath.Join(dir, "rig")
	for _, d := range []string{bin, filepath.Join(city, ".beads"), filepath.Join(rig, ".beads")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for name, body := range map[string]string{"gc": titleGCStub, "tmux": titleTmuxStub} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	r := &titleRig{t: t, log: filepath.Join(dir, "log"), city: filepath.Join(city, ".beads")}
	r.store(r.city, sessionRow("hq-s1", renameFamilies[0].meta))
	r.store(filepath.Join(rig, ".beads"), titleSubjects...)
	rigs := filepath.Join(dir, "rigs.json")
	list := `{"rigs":[` +
		`{"name":"city","path":"` + city + `","prefix":"hq","hq":true,"suspended":false,"running":true,"beads":"initialized"},` +
		`{"name":"gc-toolkit","path":"` + rig + `","prefix":"tk","hq":false,"suspended":false,"running":true,"beads":"initialized"}]}`
	if err := os.WriteFile(rigs, []byte(list), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("GC_NO_API", "1")
	t.Setenv("GC_CITY_PATH", city)
	t.Setenv("GC_SESSION_ID", "hq-s1")
	t.Setenv("TITLE_FAKE_GC", fakeGC)
	t.Setenv("STUB_RIGS", rigs)
	t.Setenv("STUB_STORE", filepath.Join(r.city, "beads.json"))
	t.Setenv("STUB_DEPS", filepath.Join(r.city, "deps.txt"))
	t.Setenv("STUB_KV", filepath.Join(r.city, "kv.txt"))
	t.Setenv("STUB_COMMENTS", filepath.Join(r.city, "comments.json"))
	t.Setenv("STUB_GC_LOG", filepath.Join(dir, "fake.log"))
	t.Setenv("STUB_LOG", r.log)
	t.Setenv("STUB_RENAME_OUT", `{"schema_version":"1","ok":true,"command":"session rename","action":"rename","session_id":"hq-s1","title":"x"}`)
	t.Setenv("STUB_RENAME_RC", "0")
	t.Setenv("STUB_RENAME_ERR", "")
	t.Setenv("STUB_SUBMIT_OUT", `{"schema_version":"1","ok":true,"target":"hq-s1","intent":"follow_up","queued":true,"outcome":"queued"}`)
	t.Setenv("STUB_SUBMIT_RC", "0")
	t.Setenv("STUB_SUBMIT_ERR", "")
	return r
}

// store makes the store at db, a .beads directory, hold rows and no edges.
func (r *titleRig) store(db string, rows ...string) {
	r.t.Helper()
	for name, body := range map[string]string{"beads.json": "[" + strings.Join(rows, ",") + "]", "deps.txt": "", "kv.txt": "", "comments.json": "[]"} {
		if err := os.WriteFile(filepath.Join(db, name), []byte(body), 0o644); err != nil {
			r.t.Fatal(err)
		}
	}
}

// session makes the city's store hold the session bead id with the metadata
// meta, in place of the beads it holds.
func (r *titleRig) session(id, meta string) { r.store(r.city, sessionRow(id, meta)) }

// calls returns the logged calls whose program and leading arguments are
// prefix, such as "gc|session|submit|".
func (r *titleRig) calls(prefix string) []string {
	r.t.Helper()
	raw, err := os.ReadFile(r.log)
	if err != nil && !os.IsNotExist(err) {
		r.t.Fatal(err)
	}
	var out []string
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		if line != "" && strings.HasPrefix(line, prefix) {
			out = append(out, line)
		}
	}
	return out
}

// read is the logged list of bead id, from the store gctk pinned by its flag,
// such as --rig=gc-toolkit, or unpinned with flag "", and "" when gctk made
// none.
func (r *titleRig) read(flag, id string) string {
	r.t.Helper()
	if flag != "" {
		flag += "|"
	}
	got := r.calls("gc|bd|" + flag + "list|--id|" + id + "|")
	if len(got) > 1 {
		r.t.Fatalf("read %s %d times: %q", id, len(got), got)
	}
	if len(got) == 0 {
		return ""
	}
	return got[0]
}

func (r *titleRig) run(args ...string) (stdout, stderr string, code int) {
	r.t.Helper()
	var o, e bytes.Buffer
	code = Run(append([]string{"session", "title"}, args...), "", &o, &e)
	return o.String(), e.String(), code
}

func TestSessionTitleUsage(t *testing.T) {
	cases := []struct {
		name string
		args []string
		env  string // GC_SESSION_ID
	}{
		{"no topic", []string{"--subject", "tk-1"}, "hq-s1"},
		{"blank topic", []string{"--topic", "  "}, "hq-s1"},
		{"unknown flag", []string{"--topic", "x", "--session-id", "hq-s1"}, "hq-s1"},
		{"flag with no value", []string{"--topic"}, "hq-s1"},
		{"newline in topic", []string{"--topic", "one\ntwo"}, "hq-s1"},
		{"newline in subject", []string{"--topic", "x", "--subject", "tk-1\ntwo"}, "hq-s1"},
		{"no session to default to", []string{"--topic", "x"}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newTitleRig(t, "")
			t.Setenv("GC_SESSION_ID", tc.env)
			if _, stderr, code := r.run(tc.args...); code != sessionExitUsage || !strings.Contains(stderr, "Usage:") {
				t.Fatalf("exit %d, stderr %q; want usage exit %d", code, stderr, sessionExitUsage)
			}
			if got := r.calls("gc|"); len(got) != 0 {
				t.Fatalf("a usage error ran %v", got)
			}
		})
	}

	t.Run("unknown verb", func(t *testing.T) {
		var o, e bytes.Buffer
		if code := Run([]string{"session", "name"}, "", &o, &e); code != sessionExitUsage {
			t.Fatalf("exit %d, want %d", code, sessionExitUsage)
		}
	})
}

func TestSessionTitle(t *testing.T) {
	fakeGC := titleFakeGC(t)
	for _, fam := range renameFamilies {
		t.Run("a "+fam.name+" session: renames, then queues /rename as a deferred submit, reading no pane and sending no nudge", func(t *testing.T) {
			r := newTitleRig(t, fakeGC)
			r.session("hq-s1", fam.meta)
			stdout, stderr, code := r.run("--subject", "tk-a8k8dpw", "--topic", "converse tab title from its topic")
			if code != sessionExitDone {
				t.Fatalf("exit %d, stderr %q", code, stderr)
			}
			title := "tk-a8k8dpw #1409 — converse tab title from its topic"
			want := []string{
				"gc|session|rename|hq-s1|" + title + "|--json|",
				"gc|session|submit|hq-s1|--intent|follow_up|/rename " + title + "|--json|",
			}
			if got := r.calls("gc|session|"); !slices.Equal(got, want) {
				t.Fatalf("session calls = %q, want %q", got, want)
			}
			if r.read("", "hq-s1") == "" {
				t.Fatalf("the session's bead was not read: %q", r.calls(""))
			}
			if got := r.calls("tmux|"); len(got) != 0 {
				t.Fatalf("read the session's pane: %q", got)
			}
			for _, line := range []string{"renamed hq-s1 to \"" + title + "\"", "queued the /rename submit: Gas City types it into hq-s1 at the session's next boundary"} {
				if !strings.Contains(stdout, line) {
					t.Fatalf("stdout %q lacks %q", stdout, line)
				}
			}
		})
	}

	t.Run("a wrapped provider takes the same call as its builtin", func(t *testing.T) {
		cases := []struct {
			name, meta string
		}{
			{"claude", `{"provider":"claude-watch","builtin_ancestor":"claude","session_name":"gc-toolkit__converse-hq-s1"}`},
			{"codex", `{"provider":"sandboxed","builtin_ancestor":"codex","session_name":"gc-toolkit__converse-hq-s1"}`},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				r := newTitleRig(t, fakeGC)
				r.session("hq-s1", tc.meta)
				if _, _, code := r.run("--topic", "x"); code != sessionExitDone || len(r.calls("gc|session|submit|hq-s1|--intent|follow_up|/rename x|--json|")) != 1 || len(r.calls("gc|session|")) != 2 {
					t.Fatalf("exit %d, calls %q, want the one submit after the rename", code, r.calls(""))
				}
			})
		}
	})

	t.Run("a provider whose name holds codex has a /rename, as Gas City reads it", func(t *testing.T) {
		r := newTitleRig(t, fakeGC)
		r.session("hq-s1", `{"provider":"my-codex","session_name":"gc-toolkit__converse-hq-s1"}`)
		if _, _, code := r.run("--topic", "x"); code != sessionExitDone || len(r.calls("gc|session|submit|")) != 1 {
			t.Fatalf("exit %d, calls %q", code, r.calls(""))
		}
	})

	t.Run("another provider: renamed, nothing typed", func(t *testing.T) {
		r := newTitleRig(t, fakeGC)
		r.session("hq-s1", `{"provider":"gemini","session_name":"gc-toolkit__converse-hq-s1"}`)
		stdout, _, code := r.run("--topic", "x")
		if code != sessionExitDone || len(r.calls("gc|session|nudge|"))+len(r.calls("gc|session|submit|")) != 0 {
			t.Fatalf("exit %d, calls %q", code, r.calls(""))
		}
		if !strings.Contains(stdout, "skipped the /rename: provider gemini has no /rename command") {
			t.Fatalf("stdout %q", stdout)
		}
	})

	t.Run("a session that records no provider: renamed, nothing typed", func(t *testing.T) {
		r := newTitleRig(t, fakeGC)
		r.session("hq-s1", `{"session_name":"gc-toolkit__converse-hq-s1"}`)
		stdout, _, code := r.run("--topic", "x")
		if code != sessionExitDone || len(r.calls("gc|session|nudge|"))+len(r.calls("gc|session|submit|")) != 0 || !strings.Contains(stdout, "skipped the /rename: session hq-s1 records no provider") {
			t.Fatalf("exit %d, stdout %q, calls %q", code, stdout, r.calls(""))
		}
	})

	t.Run("a session bead that cannot be read: renamed, nothing typed", func(t *testing.T) {
		r := newTitleRig(t, fakeGC)
		t.Setenv("STUB_LIST_FAIL_ON", "hq-s1")
		stdout, _, code := r.run("--topic", "x")
		if code != sessionExitDone || len(r.calls("gc|session|nudge|"))+len(r.calls("gc|session|submit|")) != 0 || !strings.Contains(stdout, "skipped the /rename: session hq-s1 could not be read") {
			t.Fatalf("exit %d, stdout %q, calls %q", code, stdout, r.calls(""))
		}
	})

	t.Run("an alias resolves to the id the rename reports", func(t *testing.T) {
		r := newTitleRig(t, fakeGC)
		t.Setenv("STUB_RENAME_OUT", `{"ok":true,"action":"rename","session_id":"hq-s9","title":"x"}`)
		r.session("hq-s9", `{"provider":"claude","session_name":"gc-toolkit__converse-hq-s9"}`)
		if _, _, code := r.run("--topic", "x", "--session", "gc-toolkit/gc-toolkit.tk-c1"); code != sessionExitDone {
			t.Fatalf("exit %d", code)
		}
		if got := r.calls("gc|session|rename|"); len(got) != 1 || !strings.HasPrefix(got[0], "gc|session|rename|gc-toolkit/gc-toolkit.tk-c1|") {
			t.Fatalf("rename calls = %q", got)
		}
		if r.read("", "hq-s9") == "" {
			t.Fatalf("the session bead read = %q, want hq-s9", r.calls("gc|bd|"))
		}
		if got := r.calls("gc|session|submit|hq-s9|"); len(got) != 1 {
			t.Fatalf("submit calls = %q", r.calls("gc|session|submit|"))
		}
	})

	t.Run("a failed rename fails the command and does nothing else", func(t *testing.T) {
		r := newTitleRig(t, fakeGC)
		t.Setenv("STUB_RENAME_RC", "1")
		t.Setenv("STUB_RENAME_OUT", "")
		t.Setenv("STUB_RENAME_ERR", "gc session rename: session not found")
		_, stderr, code := r.run("--topic", "x")
		if code != sessionExitNothingDone {
			t.Fatalf("exit %d, want %d", code, sessionExitNothingDone)
		}
		if !strings.Contains(stderr, "session not found") {
			t.Fatalf("stderr %q does not carry gc's error", stderr)
		}
		if got := r.calls(""); len(got) != 1 {
			t.Fatalf("ran past a failed rename: %q", got)
		}
	})

	for _, fam := range renameFamilies {
		t.Run("a failed submit exits 3, carrying gc's error, on a "+fam.name+" session", func(t *testing.T) {
			r := newTitleRig(t, fakeGC)
			r.session("hq-s1", fam.meta)
			t.Setenv("STUB_SUBMIT_RC", "1")
			t.Setenv("STUB_SUBMIT_OUT", "")
			t.Setenv("STUB_SUBMIT_ERR", "gc session submit: session has a pending interaction")
			_, stderr, code := r.run("--topic", "x")
			if code != sessionExitSubmitFailed || !strings.Contains(stderr, "the /rename submit failed") || !strings.Contains(stderr, "pending interaction") {
				t.Fatalf("exit %d, stderr %q", code, stderr)
			}
		})
	}

	t.Run("a submit gc did not queue says what it did to the session", func(t *testing.T) {
		r := newTitleRig(t, fakeGC)
		t.Setenv("STUB_SUBMIT_OUT", `{"ok":true,"intent":"follow_up","queued":false,"outcome":"submitted"}`)
		stdout, _, code := r.run("--topic", "x")
		if code != sessionExitDone || !strings.Contains(stdout, "submitted /rename to hq-s1: Gas City resumed the session for it, lifting any operator hold") || strings.Contains(stdout, "queued") {
			t.Fatalf("exit %d, stdout %q", code, stdout)
		}
	})

	t.Run("a submit gc answers otherwise gives gc's answer, claiming no resume", func(t *testing.T) {
		r := newTitleRig(t, fakeGC)
		t.Setenv("STUB_SUBMIT_OUT", `{"schema_version":"1","ok":true,"target":"hq-s1","intent":"follow_up","queued":false,"outcome":"accepted","op_id":"op-1","key":"k-1"}`)
		stdout, _, code := r.run("--topic", "x")
		if code != sessionExitDone || !strings.Contains(stdout, `submitted /rename to hq-s1: gc session submit answered "accepted", not queued`) || strings.Contains(stdout, "resumed") {
			t.Fatalf("exit %d, stdout %q", code, stdout)
		}
	})
}

// TestSessionTitleItems covers each combination of the items a title is made
// of, which the session record and the typed /rename both carry, on each family.
// A subject's pull request is the one its record names, read from the subject's
// own store.
func TestSessionTitleItems(t *testing.T) {
	fakeGC := titleFakeGC(t)
	cases := []struct {
		name  string
		args  []string
		title string
	}{
		{"subject, its PR and topic", []string{"--subject", "tk-a8k8dpw", "--topic", "show the PR on the tab"}, "tk-a8k8dpw #1409 — show the PR on the tab"},
		{"a PR its record holds as a string", []string{"--subject", "tk-str", "--topic", "t"}, "tk-str #697 — t"},
		{"a closed subject's PR", []string{"--subject", "tk-merged", "--topic", "t"}, "tk-merged #1914 — t"},
		{"a subject whose record names no PR", []string{"--subject", "tk-nopr", "--topic", "show the PR on the tab"}, "tk-nopr — show the PR on the tab"},
		{"the topic alone", []string{"--topic", "triage the review queue"}, "triage the review queue"},
		{"a blank subject is not given", []string{"--subject", " ", "--topic", "t"}, "t"},
		{"the flags in another order", []string{"--topic", "t", "--subject", " tk-a8k8dpw "}, "tk-a8k8dpw #1409 — t"},
	}
	for _, tc := range cases {
		for _, fam := range renameFamilies {
			t.Run(tc.name+", on a "+fam.name+" session", func(t *testing.T) {
				r := newTitleRig(t, fakeGC)
				r.session("hq-s1", fam.meta)
				stdout, stderr, code := r.run(tc.args...)
				if code != sessionExitDone {
					t.Fatalf("exit %d, stderr %q", code, stderr)
				}
				if got := r.calls("gc|session|rename|"); len(got) != 1 || got[0] != "gc|session|rename|hq-s1|"+tc.title+"|--json|" {
					t.Fatalf("rename calls = %q, want the title %q", got, tc.title)
				}
				if got := r.calls("gc|session|submit|"); len(got) != 1 || got[0] != "gc|session|submit|hq-s1|--intent|follow_up|/rename "+tc.title+"|--json|" {
					t.Fatalf("submit calls = %q, want /rename %q", got, tc.title)
				}
				if want := "renamed hq-s1 to \"" + tc.title + "\""; !strings.Contains(stdout, want) {
					t.Fatalf("stdout %q lacks %q", stdout, want)
				}
			})
		}
	}

	t.Run("no subject reads no store but the session's", func(t *testing.T) {
		r := newTitleRig(t, fakeGC)
		if _, stderr, code := r.run("--subject", " ", "--topic", "t"); code != sessionExitDone {
			t.Fatalf("exit %d, stderr %q", code, stderr)
		}
		if got := r.calls("gc|bd|"); len(got) != 1 || r.read("", "hq-s1") == "" {
			t.Fatalf("store calls = %q, want the session bead's read alone", got)
		}
	})

	t.Run("the subject is read from its rig's store before the rename", func(t *testing.T) {
		r := newTitleRig(t, fakeGC)
		if _, stderr, code := r.run("--subject", "tk-a8k8dpw", "--topic", "t"); code != sessionExitDone {
			t.Fatalf("exit %d, stderr %q", code, stderr)
		}
		read := r.read("--rig=gc-toolkit", "tk-a8k8dpw")
		all := r.calls("")
		if read == "" || slices.Index(all, read) > slices.IndexFunc(all, func(c string) bool { return strings.HasPrefix(c, "gc|session|rename|") }) {
			t.Fatalf("calls = %q, want the subject read from the rig's store ahead of the rename", all)
		}
	})
}

// TestSessionTitleSubjectUnread covers a subject whose pull request cannot be
// known: the command titles nothing, renames nothing and types nothing, and
// says why.
func TestSessionTitleSubjectUnread(t *testing.T) {
	fakeGC := titleFakeGC(t)
	cases := []struct {
		name, subject string
		env           map[string]string
		why           string
	}{
		{"a subject its store does not hold", "tk-gone", nil,
			"tk-gone did not read, so whether it has a pull request is unknown: its store holds no such bead"},
		{"a store whose list fails", "tk-a8k8dpw", map[string]string{"STUB_LIST_FAIL_ON": "tk-a8k8dpw"},
			"tk-a8k8dpw did not read, so whether it has a pull request is unknown: the store's read failed: gc bd list exited 1"},
		{"a gc that names no store", "tk-a8k8dpw", map[string]string{"STUB_FAIL_ON": "bd where"},
			"tk-a8k8dpw did not read, so whether it has a pull request is unknown: the store's read failed: gc bd where did not name the store"},
		{"a record that names its PR by anything but a number", "tk-badpr", nil,
			`tk-badpr's pr_number is "#41", not a pull request's number`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newTitleRig(t, fakeGC)
			for k, v := range tc.env {
				t.Setenv(k, v)
			}
			stdout, stderr, code := r.run("--subject", tc.subject, "--topic", "t")
			if code != sessionExitNothingDone {
				t.Fatalf("exit %d, stdout %q, stderr %q; want %d", code, stdout, stderr, sessionExitNothingDone)
			}
			if want := "gctk session title: nothing is titled, because " + tc.why; !strings.Contains(stderr, want) {
				t.Fatalf("stderr %q lacks %q", stderr, want)
			}
			if got := r.calls("gc|session|"); len(got) != 0 {
				t.Fatalf("a subject that did not read went on to %q", got)
			}
			if stdout != "" {
				t.Fatalf("stdout %q, want nothing", stdout)
			}
		})
	}
}
