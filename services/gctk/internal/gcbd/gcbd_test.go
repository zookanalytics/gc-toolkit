package gcbd

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestScrubDeletesEveryC0Byte(t *testing.T) {
	// Every C0 byte (U+0000–U+001F) goes, LF included; DEL (0x7f) and ordinary
	// text stay, because JSON forbids raw only the C0 range inside a string.
	in := []byte("a\x00b\x1fc\td\ne\rf\x7fg")
	if got, want := string(Scrub(in)), "abcdef\x7fg"; got != want {
		t.Fatalf("Scrub = %q, want %q", got, want)
	}
}

// The scrubbers are interchangeable or they are not: a subcommand ported from a
// script must read every payload the script's `tr -d '\000-\037'` scrub let
// through, or the port refuses a bead its script read. A raw TAB, LF, or CR
// inside a string is invalid JSON, and both must strip it.
func TestScrubAcceptsWhatTheShellScrubAccepts(t *testing.T) {
	for _, tc := range []struct{ name, raw string }{
		{"raw tab in a JSON string", `[{"id":"b-1","notes":"col\tcol","metadata":{}}]`},
		{"raw LF in a JSON string", `[{"id":"b-1","notes":"line\nline","metadata":{}}]`},
		{"raw CR in a JSON string", `[{"id":"b-1","notes":"line\rline","metadata":{}}]`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw := []byte(strings.NewReplacer(`\t`, "\t", `\n`, "\n", `\r`, "\r").Replace(tc.raw))
			if err := json.Unmarshal(raw, &[]Bead{}); err == nil {
				t.Fatal("fixture is not actually invalid JSON; the scrubber would prove nothing")
			}
			var rows []Bead
			if err := json.Unmarshal(Scrub(raw), &rows); err != nil {
				t.Fatalf("scrubbed payload still will not decode: %v", err)
			}
			if len(rows) != 1 || rows[0].ID != "b-1" {
				t.Fatalf("decoded %+v, want one bead b-1", rows)
			}
		})
	}
}

func TestScrubMakesAControlLacedPayloadDecodable(t *testing.T) {
	// The shape that breaks a live `bd show --json`: a raw control byte inside a
	// string literal, which is invalid JSON until it is stripped.
	raw := []byte(`[{"id":"b-1","notes":"line\x01two","metadata":{}}]`)
	raw = []byte(strings.Replace(string(raw), `\x01`, "\x01", 1))
	if err := json.Unmarshal(raw, &[]Bead{}); err == nil {
		t.Fatal("fixture is not actually invalid JSON; the scrubber would prove nothing")
	}
	var rows []Bead
	if err := json.Unmarshal(Scrub(raw), &rows); err != nil {
		t.Fatalf("scrubbed payload still will not decode: %v", err)
	}
	if len(rows) != 1 || rows[0].ID != "b-1" {
		t.Fatalf("decoded %+v, want one bead b-1", rows)
	}
}

// decode is the Show path's decode, without the subprocess.
func decode(t *testing.T, payload string) *Bead {
	t.Helper()
	dec := json.NewDecoder(strings.NewReader(payload))
	dec.UseNumber()
	var rows []Bead
	if err := dec.Decode(&rows); err != nil {
		t.Fatalf("decode %s: %v", payload, err)
	}
	return &rows[0]
}

// A row's metadata answers the store's own questions of it: whether the row has
// a key, in any form, and the key's text as bd's listing compares it. Its whole
// metadata prints as text the way jq's `(v // "") | tostring` renders each
// value, a number in its literal spelling and a false, like a null, as empty.
func TestTheRowsMetadataAnswersTheStoresQuestions(t *testing.T) {
	b := decode(t, `[{"id":"b","metadata":{
		"s":"text","e":"","n":12,"f":1.50,"t":true,"no":false,"null":null,"obj":{"k":"v"}}}]`)
	for _, tc := range []struct {
		key, text, printed string
		has                bool
	}{
		{"s", "text", "text", true},
		{"e", "", "", true},
		{"n", "12", "12", true},
		{"f", "1.50", "1.50", true},
		{"t", "true", "true", true},
		{"no", "false", "", true},
		{"null", "null", "", true},
		{"obj", `{"k":"v"}`, `{"k":"v"}`, true},
		{"absent", "", "", false},
	} {
		printed, inMap := b.MetadataStrings()[tc.key]
		if b.HasKey(tc.key) != tc.has || b.KeyText(tc.key) != tc.text || printed != tc.printed || inMap != tc.has {
			t.Errorf("%s: HasKey %t, KeyText %q, printed %q (in the map %t); want %t, %q, %q",
				tc.key, b.HasKey(tc.key), b.KeyText(tc.key), printed, inMap, tc.has, tc.text, tc.printed)
		}
	}
}

func TestStatusLowerAndStringAccessors(t *testing.T) {
	b := decode(t, `[{"id":"b","status":"CLOSED","assignee":null,"notes":"n"}]`)
	if got := b.StatusLower(); got != "closed" {
		t.Errorf("StatusLower = %q, want %q", got, "closed")
	}
	if got := b.AssigneeString(); got != "" {
		t.Errorf("AssigneeString = %q, want empty for null", got)
	}
	if got := b.NotesString(); got != "n" {
		t.Errorf("NotesString = %q, want %q", got, "n")
	}
}

func TestTheMetadataOfNoRowIsEmpty(t *testing.T) {
	var b *Bead
	if b.HasKey("anything") || b.KeyText("anything") != "" || len(b.MetadataStrings()) != 0 {
		t.Errorf("no row has a key %t, its text %q, its metadata %v; want none", b.HasKey("anything"), b.KeyText("anything"), b.MetadataStrings())
	}
}

// A `gc bd dep list <bead> --type blocks --json` row carries the far bead's
// issue_type and await_type, the two fields person.IsHumanGate reads, and bd
// leaves an empty field out of the row. The decode keeps each as the row has
// it, an absent or null one as empty.
func TestRowsCarryTheGateFields(t *testing.T) {
	for _, tc := range []struct {
		name, row            string
		issueType, awaitType string
	}{
		{"human gate", `[{"id":"g","issue_type":"gate","await_type":"human","await_id":"k","status":"open","dependency_type":"blocks"}]`, "gate", "human"},
		{"a gate with no await type", `[{"id":"g","issue_type":"gate","status":"open"}]`, "gate", ""},
		{"a gate of another await type", `[{"id":"g","issue_type":"gate","await_type":"timer"}]`, "gate", "timer"},
		{"a task", `[{"id":"t","issue_type":"task","await_type":"human"}]`, "task", "human"},
		{"a null await type", `[{"id":"g","issue_type":"gate","await_type":null}]`, "gate", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := decode(t, tc.row)
			if got := b.IssueTypeString(); got != tc.issueType {
				t.Errorf("IssueTypeString = %q, want %q", got, tc.issueType)
			}
			if b.AwaitType != tc.awaitType {
				t.Errorf("AwaitType = %q, want %q", b.AwaitType, tc.awaitType)
			}
		})
	}
	if got := decode(t, `[{"id":"g","issue_type":"gate","await_type":"human","await_id":"pr-comments.7.x"}]`).AwaitID; got != "pr-comments.7.x" {
		t.Errorf("AwaitID = %q, want the situation key", got)
	}
}

// The scripts read `gc bd show ... | scrub | jq '.[0] // empty'` with no
// pipefail: a payload printed beside a non-zero exit is a bead there. Show must
// agree, or a bead the scripts read as there reads as missing whenever `gc` also
// warned.
func TestShowReadsThePayloadWhateverGcExitsWith(t *testing.T) {
	bin := t.TempDir()
	stub := "#!/bin/sh\necho '[{\"id\":\"b-1\",\"status\":\"open\",\"metadata\":{\"merge_result\":\"pull_request\"}}]'\nexit 1\n"
	if err := os.WriteFile(filepath.Join(bin, "gc"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	b := New().Show("b-1")
	if b == nil {
		t.Fatal("Show = nil for a payload printed beside exit 1; the scripts' read would have read it")
	}
	if got := b.KeyText("merge_result"); got != "pull_request" {
		t.Errorf("merge_result = %q, want pull_request", got)
	}
	// A gc that cannot run at all is still unreadable. The stub's dir is the
	// whole PATH, so the lookup cannot pass over the stub to another gc.
	if err := os.Chmod(filepath.Join(bin, "gc"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	if New().Show("b-1") != nil {
		t.Error("Show != nil when gc could not be started")
	}
}

// List decodes the array `gc bd list` prints, and fails CLOSED (ok=false) on
// anything that is not an array — the same signal the scripts got from
// `jq -e 'type == "array"'`. An empty selection is `[]`: rows nil, ok true.
func TestListDecodesArrayAndFailsClosed(t *testing.T) {
	writeGC := func(t *testing.T, body string) {
		t.Helper()
		bin := t.TempDir()
		if err := os.WriteFile(filepath.Join(bin, "gc"), []byte("#!/bin/sh\n"+body), 0o755); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	}

	t.Run("two rows", func(t *testing.T) {
		writeGC(t, `echo '[{"id":"k1","metadata":{"task_kind":"rework"}},{"id":"k2","metadata":{}}]'`)
		rows, ok := New().List("--metadata-field", "task_kind=rework")
		if !ok || len(rows) != 2 {
			t.Fatalf("List = (%d rows, ok=%v), want (2, true)", len(rows), ok)
		}
	})

	t.Run("empty selection is ok", func(t *testing.T) {
		writeGC(t, `echo '[]'`)
		rows, ok := New().List()
		if !ok || len(rows) != 0 {
			t.Fatalf("List on [] = (%d rows, ok=%v), want (0, true)", len(rows), ok)
		}
	})

	t.Run("a non-array fails closed", func(t *testing.T) {
		// bd show returns an object when nothing resolves; a list that answered
		// that way must not read as an empty result.
		writeGC(t, `echo '{"error":"nope"}'`)
		if _, ok := New().List(); ok {
			t.Error("List on an object = ok true; want ok false (fail closed)")
		}
	})

	t.Run("gc that cannot run fails closed", func(t *testing.T) {
		bin := t.TempDir() // no gc in it
		t.Setenv("PATH", bin)
		if _, ok := New().List(); ok {
			t.Error("List with no gc on PATH = ok true; want ok false")
		}
	})

	// bd_list's contract (bd-lib.sh), which List keeps: a store error
	// mid-query can print an empty or partial array and exit 1, and a caller
	// that read it would merge on that partial view.
	t.Run("a non-zero exit fails closed whatever was printed", func(t *testing.T) {
		writeGC(t, "echo '[]'\nexit 1\n")
		if _, ok := New().List(); ok {
			t.Error("List on [] beside exit 1 = ok true; want ok false (bd_list fails a non-zero exit)")
		}
		writeGC(t, "echo '[{\"id\":\"k1\",\"metadata\":{}}]'\nexit 1\n")
		if _, ok := New().List(); ok {
			t.Error("List on a row beside exit 1 = ok true; want ok false")
		}
	})

	t.Run("a bare null or empty stdout fails closed", func(t *testing.T) {
		writeGC(t, "echo 'null'\n")
		if _, ok := New().List(); ok {
			t.Error("List on null = ok true; want ok false (null is not an array)")
		}
		writeGC(t, "exit 0\n")
		if _, ok := New().List(); ok {
			t.Error("List on empty stdout = ok true; want ok false")
		}
	})

	// `jq -e 'type == "array"'` fails the whole stream on `[]garbage`, so bytes
	// after the array make the read unreadable at exit 0 too: the rows ahead of
	// them are a view cut short, whether or not the array was empty.
	t.Run("anything after the array fails closed", func(t *testing.T) {
		for _, arr := range []string{`[]`, `[{"id":"k1","metadata":{}}]`} {
			for _, tail := range []string{`garbage`, `{"id":"k2","metad`, `[]`} {
				writeGC(t, "printf '%s\\n' '"+arr+tail+"'\n")
				if _, ok := New().List(); ok {
					t.Errorf("List on %s%s = ok true; want ok false", arr, tail)
				}
			}
		}
		// The control: whitespace after the array is no tail.
		writeGC(t, "printf '[{\"id\":\"k1\",\"metadata\":{}}]  \\n\\n'\n")
		if rows, ok := New().List(); !ok || len(rows) != 1 {
			t.Errorf("List on an array and trailing whitespace = (%d rows, ok=%v), want (1, true)", len(rows), ok)
		}
	})
}

// DepList shares List's decode and its strict exit contract: an edge probe that
// failed is not "no dependencies".
func TestDepListFailsClosedLikeList(t *testing.T) {
	writeGC := func(t *testing.T, body string) {
		t.Helper()
		bin := t.TempDir()
		if err := os.WriteFile(filepath.Join(bin, "gc"), []byte("#!/bin/sh\n"+body), 0o755); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	}
	writeGC(t, "echo '[{\"id\":\"blk\",\"status\":\"open\",\"metadata\":{}}]'\n")
	rows, ok := New().DepList("a", "--direction=down", "-t", "blocks", "--json")
	if !ok || len(rows) != 1 || rows[0].ID != "blk" {
		t.Fatalf("DepList = (%+v, ok=%v), want one row blk", rows, ok)
	}
	writeGC(t, "echo '[]'\nexit 1\n")
	if _, ok := New().DepList("a"); ok {
		t.Error("DepList on [] beside exit 1 = ok true; want ok false")
	}
	writeGC(t, "echo 'not-json'\n")
	if _, ok := New().DepList("a"); ok {
		t.Error("DepList on garbage = ok true; want ok false")
	}
	for _, out := range []string{`[]garbage`, `[{"id":"blk","status":"open","metadata":{}}]garbage`} {
		writeGC(t, "printf '%s\\n' '"+out+"'\n")
		if _, ok := New().DepList("a"); ok {
			t.Errorf("DepList on %s = ok true; want ok false (bytes after the array)", out)
		}
	}
}

// Show is the lenient read, the shell's `gc bd show ... | jq -c '.[0] // empty'`
// with jq's exit unread: jq prints the first array's row before it reaches the
// bytes after it. The same bytes fail List's strict read.
func TestShowReadsTheFirstArrayWhateverFollowsIt(t *testing.T) {
	t.Setenv("GC_NO_API", "1")
	bin := t.TempDir()
	stub := "#!/bin/sh\nprintf '%s\\n' '[{\"id\":\"b-1\",\"status\":\"open\",\"metadata\":{}}]garbage'\n"
	if err := os.WriteFile(filepath.Join(bin, "gc"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	if b := New().Show("b-1"); b == nil || b.ID != "b-1" {
		t.Fatalf("Show = %+v, want bead b-1: the shell's read prints it before the garbage", b)
	}
	if _, ok := New().List(); ok {
		t.Error("List on the same bytes = ok true; want ok false")
	}
}

// jq's `.status // "open"` substitutes only for a null or absent status. An
// empty string is a status of its own, and a liveness test keyed on the
// substitution must not read it as open.
func TestStatusLowerOrSubstitutesOnlyForNullOrAbsent(t *testing.T) {
	for _, tc := range []struct{ name, row, want string }{
		{"absent", `[{"id":"b"}]`, "open"},
		{"null", `[{"id":"b","status":null}]`, "open"},
		{"empty string", `[{"id":"b","status":""}]`, ""},
		{"set", `[{"id":"b","status":"IN_PROGRESS"}]`, "in_progress"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := decode(t, tc.row).StatusLowerOr("open"); got != tc.want {
				t.Errorf("StatusLowerOr(open) = %q, want %q", got, tc.want)
			}
		})
	}
	if got := decode(t, `[{"id":"b","status":null}]`).StatusLower(); got != "" {
		t.Errorf("StatusLower on a null status = %q, want empty", got)
	}
}

// bd update exits 13 when every failure is a stale --if-status or --if-assignee
// guard, and nothing was written. Update reads that exit as ErrGuard and keeps
// the exit itself, and any other failure is not ErrGuard.
func TestAnUpdateAGuardRefusedIsErrGuard(t *testing.T) {
	bin := t.TempDir()
	stub := "#!/bin/sh\necho \"Error: precondition failed\" >&2\nexit \"${STUB_EXIT:-13}\"\n"
	if err := os.WriteFile(filepath.Join(bin, "gc"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	_, err := New().Update("b-1", "--if-status=open", "--status=closed")
	if !errors.Is(err, ErrGuard) || ExitCode(err) != 13 {
		t.Fatalf("a guard's refusal read as %v (exit %d)", err, ExitCode(err))
	}
	t.Setenv("STUB_EXIT", "1")
	if _, err := New().Update("b-1", "--status=closed"); err == nil || errors.Is(err, ErrGuard) {
		t.Fatalf("another failure read as %v", err)
	}
}

// A create names its store, its title and its arguments, and answers with the
// id bd's reply names. A reply that names no bead, or a create that exits
// non-zero, is an error that says whether the bead was filed is unknown, with
// bd's own words.
func TestACreateAnswersTheIDItsReplyNames(t *testing.T) {
	bin := t.TempDir()
	log := filepath.Join(bin, "args")
	stub := "#!/bin/sh\nfor a in \"$@\"; do printf '%s\\n' \"$a\"; done > '" + log + "'\nprintf '%s' \"$STUB_REPLY\"\nexit \"${STUB_EXIT:-0}\"\n"
	if err := os.WriteFile(filepath.Join(bin, "gc"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	session(t, "gc-toolkit", "/rig", "")
	for _, reply := range []string{`{"id":"tk-9","title":"t"}`, `[{"id":"tk-9"}]`} {
		t.Setenv("STUB_REPLY", reply)
		id, err := New().In("/rig/.beads").Create("withdraw", "-t", "task", "--deps", "blocks:tk-1")
		if err != nil || id != "tk-9" {
			t.Fatalf("the reply %s read as %q, %v", reply, id, err)
		}
	}
	raw, _ := os.ReadFile(log)
	if got, want := string(raw), "bd\n--rig=gc-toolkit\ncreate\n--title\nwithdraw\n--json\n-t\ntask\n--deps\nblocks:tk-1\n"; got != want {
		t.Fatalf("the create ran %q, want %q", got, want)
	}
	t.Setenv("STUB_REPLY", `{"error":"write commit result indeterminate","schema_version":1}`)
	t.Setenv("STUB_EXIT", "1")
	if _, err := New().Create("withdraw"); err == nil || !strings.Contains(err.Error(), "unknown") ||
		!strings.Contains(err.Error(), "indeterminate") {
		t.Fatalf("a failed create read as %v", err)
	}
	t.Setenv("STUB_REPLY", `{"title":"t"}`)
	t.Setenv("STUB_EXIT", "0")
	if _, err := New().Create("withdraw"); err == nil || !strings.Contains(err.Error(), "named no bead") {
		t.Fatalf("a reply that named no bead read as %v", err)
	}
}

// Comment hands its text to `gc bd comment <id> --stdin` on the call's input,
// so a text that opens with a dash reaches bd as the comment and not as a
// flag, and a comment gc refuses is an error that carries what gc said.
func TestCommentHandsItsTextToBdOnItsInput(t *testing.T) {
	bin := t.TempDir()
	log := filepath.Join(bin, "calls")
	stub := "#!/bin/sh\nprintf '%s\\n' \"$*\" > '" + log + "'\ncat >> '" + log + "'\n" +
		"[ \"$STUB_EXIT\" = 0 ] || { echo 'Error: issue b-1 not found' >&2; exit \"$STUB_EXIT\"; }\n"
	if err := os.WriteFile(filepath.Join(bin, "gc"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("STUB_EXIT", "0")
	text := "- found x\n- measured y"
	if _, err := New().Comment("b-1", text); err != nil {
		t.Fatal(err)
	}
	if raw, _ := os.ReadFile(log); string(raw) != "bd comment b-1 --stdin\n"+text {
		t.Errorf("gc got %q; want the comment on its input", raw)
	}
	t.Setenv("STUB_EXIT", "1")
	if out, err := New().Comment("b-1", text); err == nil || out != "Error: issue b-1 not found" {
		t.Errorf("a comment gc refused = %q, %v; want an error with what gc said", out, err)
	}
}
