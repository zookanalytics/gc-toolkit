// Package gcbd is gctk's store adapter: the one package that reaches the bead
// store (docs/gctk-architecture.md, "The adapters"). It uses `gc bd` for writes,
// for reads and for the blocked set, and the supervisor API for the cached read
// a caller names. The ledger reaches it through [Store], which gcbd/fake
// implements in memory for the domains' tests. Above the ledger, only the
// files services/gctk/layers_test.go names call [Client] directly.
//
// A bead READ is named for what it guarantees. Show forks `gc bd show`, so it
// sees the latest write and carries the bead's notes, and every read takes it
// unless [Client.ShowCached] lets the read take the cache. ShowCached goes
// through the running supervisor's pooled, process-lifetime Dolt connection
// over HTTP and falls back to forking `gc bd show` only when that daemon is
// unreachable, so a read on the healthy path neither forks nor opens its own
// Dolt connection. Its answer can lag a fresh write, and its row, Gas City's,
// leaves out or recasts some of what `gc bd show` carries. Its doc comment
// names what, and is the contract for when a read may take it.
// Writes (Update) and every forked read shell out to `gc` exactly as the shell
// scripts do, which keeps the observability, the stub surface and the
// permissions surface of those paths identical across the port: the same
// invocations appear in the same logs, and the same test stubs serve them.
//
// The accessors of a row's own fields mirror the jq expressions the scripts
// used, including their corners: `(.x // "") | tostring` treats BOTH null and
// false as absent. A metadata key is the ledger's to read, through the key's
// declaration, so a row answers here only the store's own questions of its
// metadata: whether it has a key and the text bd's listing compares, and the
// whole metadata as text for a reader outside gctk.
package gcbd

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/daemon"
)

// Bead is one row of `gc bd show --json`, decoded far enough for the fields the
// cadence reads. Metadata values keep their JSON types so Meta can reproduce
// jq's tostring. Status is a pointer because jq's `.status // "open"` tells a
// null or absent status from an empty string, so the decode has to keep that
// distinction too. Dependencies keeps its JSON shape as well, so a row shape no
// reader expects still decodes the bead, and so does IssueType, which
// IssueTypeString reads as jq's tostring. IssueType, AwaitType and AwaitID are
// the fields that make a bead a human gate (person.IsHumanGate); `gc bd dep list`
// carries them on each far bead's row, and bd leaves a field out of a row when
// its value is empty. DependencyType is the edge a `gc bd show` row's
// dependency was reached by, and is empty on any other row. Description,
// Priority, Labels, CreatedAt, UpdatedAt and CloseReason keep their JSON shapes
// too, each read through its accessor, and so do Ephemeral, NoHistory and
// IsTemplate, the columns that put a row in the store's ephemeral plane or make
// it a template, and CommentCount, the number of comments bd counts on the bead,
// which a row carries in place of the comments themselves.
type Bead struct {
	ID           string         `json:"id"`
	Title        string         `json:"title"`
	Status       *string        `json:"status"`
	ClosedAt     any            `json:"closed_at"`
	CloseReason  any            `json:"close_reason"`
	Assignee     any            `json:"assignee"`
	Notes        any            `json:"notes"`
	Metadata     map[string]any `json:"metadata"`
	Dependencies any            `json:"dependencies"`
	IssueType    any            `json:"issue_type"`
	AwaitType    string         `json:"await_type"`
	AwaitID      string         `json:"await_id"`
	Description  any            `json:"description"`
	Priority     any            `json:"priority"`
	Labels       any            `json:"labels"`
	CreatedAt    any            `json:"created_at"`
	UpdatedAt    any            `json:"updated_at"`
	Ephemeral    any            `json:"ephemeral"`
	NoHistory    any            `json:"no_history"`
	IsTemplate   any            `json:"is_template"`
	CommentCount any            `json:"comment_count"`

	DependencyType string `json:"dependency_type"`
}

// Scrub strips every C0 control byte (U+0000–U+001F), the range JSON requires
// escaped inside a string; a raw one — LF and TAB alike — makes the payload
// invalid JSON. Every byte above 0x1F passes through, DEL included, which JSON
// permits raw. It accepts exactly what the scripts' control-char-scrub block
// accepts (`tr -d '\000-\037'`), so a subcommand ported from a script reads
// every payload that script read.
func Scrub(b []byte) []byte {
	return bytes.Map(func(r rune) rune {
		if r < 0x20 {
			return -1
		}
		return r
	}, b)
}

// jqString reproduces `(v // "") | tostring`.
func jqString(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case bool:
		if !t {
			return "" // `//` treats false as absent
		}
		return "true"
	case string:
		return t
	case json.Number:
		return t.String()
	default:
		raw, err := json.Marshal(t)
		if err != nil {
			return ""
		}
		return string(raw)
	}
}

// MetadataStrings is every metadata value the row holds, each as text, as
// `(.metadata[k] // "") | tostring` renders it, for a reader outside gctk that
// reads a bead's row as text.
func (b *Bead) MetadataStrings() map[string]string {
	if b == nil {
		return map[string]string{}
	}
	out := make(map[string]string, len(b.Metadata))
	for k, v := range b.Metadata {
		out[k] = jqString(v)
	}
	return out
}

// HasKey reports whether the row has the key, in any form, a null, a false and
// a blank text among them, as bd's `--has-metadata-key` selects a row.
func (b *Bead) HasKey(key string) bool {
	if b == nil {
		return false
	}
	_, ok := b.Metadata[key]
	return ok
}

// KeyText is the key's value as bd's `--metadata-field` compares it,
// JSON_UNQUOTE(JSON_EXTRACT(metadata, '$.<key>')): a string is itself, and any
// other value is its JSON text, a false as "false" and a null as "null". It is
// "" when the row lacks the key.
func (b *Bead) KeyText(key string) string {
	if b == nil {
		return ""
	}
	v, ok := b.Metadata[key]
	if !ok {
		return ""
	}
	switch t := v.(type) {
	case nil:
		return "null"
	case string:
		return t
	case bool:
		return strconv.FormatBool(t)
	case json.Number:
		return t.String()
	default:
		raw, _ := json.Marshal(t)
		return string(raw)
	}
}

// AssigneeString returns `.assignee // "" | tostring`.
func (b *Bead) AssigneeString() string { return jqString(b.Assignee) }

// NotesString returns `.notes // "" | tostring`.
func (b *Bead) NotesString() string { return jqString(b.Notes) }

// IssueTypeString returns `.issue_type // "" | tostring`.
func (b *Bead) IssueTypeString() string { return jqString(b.IssueType) }

// ClosedAtString returns `.closed_at // "" | tostring`.
func (b *Bead) ClosedAtString() string { return jqString(b.ClosedAt) }

// DescriptionString returns `.description // "" | tostring`.
func (b *Bead) DescriptionString() string { return jqString(b.Description) }

// CreatedAtString returns `.created_at // "" | tostring`.
func (b *Bead) CreatedAtString() string { return jqString(b.CreatedAt) }

// UpdatedAtString returns `.updated_at // "" | tostring`.
func (b *Bead) UpdatedAtString() string { return jqString(b.UpdatedAt) }

// CloseReasonString returns `.close_reason // "" | tostring`.
func (b *Bead) CloseReasonString() string { return jqString(b.CloseReason) }

// PriorityInt returns the bead's priority, 0 when the row carries none or one
// that is not a whole number.
func (b *Bead) PriorityInt() int { return wholeNumber(b.Priority) }

// CommentCountInt returns the number of comments bd counts on the bead, 0 when
// the row carries none or one that is not a whole number.
func (b *Bead) CommentCountInt() int { return wholeNumber(b.CommentCount) }

// wholeNumber is a row's JSON number as an int, 0 for none or one that is not a
// whole number.
func wholeNumber(v any) int {
	switch t := v.(type) {
	case json.Number:
		if n, err := t.Int64(); err == nil {
			return int(n)
		}
	case float64:
		if t == float64(int(t)) {
			return int(t)
		}
	}
	return 0
}

// InEphemeralPlane reports whether the store keeps the bead in its ephemeral
// plane, bd's wisps table: a wisp, or a row stored with no history. bd's
// listing leaves that plane out unless asked.
func (b *Bead) InEphemeralPlane() bool { return b.Ephemeral == true || b.NoHistory == true }

// Template reports whether the bead is a template molecule, which bd's listing
// leaves out unless asked.
func (b *Bead) Template() bool { return b.IsTemplate == true }

// hiddenTypes are the issue types bd's listing leaves out unless asked: gates,
// and the infrastructure types agent, role and message (`gc bd list --help`,
// --include-gates and --include-infra).
var hiddenTypes = []string{"gate", "agent", "role", "message"}

// ListedByDefault reports whether bd's listing shows the bead when asked for
// nothing more: it is outside the ephemeral plane, no template molecule, and of
// no issue type the listing hides.
func (b *Bead) ListedByDefault() bool {
	return !b.InEphemeralPlane() && !b.Template() && !slices.Contains(hiddenTypes, strings.ToLower(b.IssueTypeString()))
}

// LabelStrings returns the bead's labels, in the row's order, leaving out a
// label that is not a string.
func (b *Bead) LabelStrings() []string {
	list, _ := b.Labels.([]any)
	var out []string
	for _, l := range list {
		if s, ok := l.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

// StatusLower returns `.status // "" | tostring | ascii_downcase`.
func (b *Bead) StatusLower() string { return b.StatusLowerOr("") }

// StatusLowerOr returns `(.status // def) | ascii_downcase`. def stands in only
// for a null or absent status; an empty-string status stays empty, which is
// what jq's `//` does with it.
func (b *Bead) StatusLowerOr(def string) string {
	if b.Status == nil {
		return strings.ToLower(def)
	}
	return strings.ToLower(*b.Status)
}

// daemonTimeout bounds one supervisor-API read. A loopback read from a pooled
// connection answers in well under this even under load; the bound only caps a
// wedged-but-listening daemon so a read falls back to `gc bd` rather than hang.
const daemonTimeout = 5 * time.Second

// maxDaemonBody caps the response body a read will buffer, so a runaway payload
// cannot exhaust memory. One bead is kilobytes; a megabyte is slack.
const maxDaemonBody = 1 << 20

// Client reads and writes beads. bin is the `gc` binary resolved through PATH,
// which is what puts the test stubs in the path of every subprocess call; the
// write path, Show and ShowCached's fallback fork it. httpc/baseURL/city carry
// the supervisor-API read path and are all empty when it is off (GC_NO_API, no
// city in the environment, no discoverable supervisor, or a pinned store), in
// which case ShowCached reads straight through bin. pin is the store a pinned
// client names on every call ([Client.In]), nil for the store gc resolves.
// rigs is the city's rig list a pin is looked up in, shared by the client and
// every copy made of it. ctx ends every call the client forks
// ([Client.WithContext]), and is nil for a client whose calls run to their end.
type Client struct {
	bin     string
	httpc   *http.Client
	baseURL string
	city    func() (name, why string)
	pin     *pin
	rigs    *rigList
	ctx     context.Context
}

// A pin is the store a pinned client names, its .beads directory, and the gc
// flag that names it on a `gc bd` call once a call has resolved it
// ([Client.scopeFlag]).
type pin struct {
	db   string
	mu   sync.Mutex
	flag string
}

// rigList is the city's rig list, as `gc rig list --json` names it, kept once
// a read of it has answered.
type rigList struct {
	mu   sync.Mutex
	read bool
	rows []rigRow
}

// rigRow is one rig of the list: its name and its folder, whose .beads holds
// its store. hq marks the city's own row, whose folder is the city's.
type rigRow struct {
	Name string `json:"name"`
	Path string `json:"path"`
	HQ   bool   `json:"hq"`
}

// stopGrace is how long a call stopped by its context may hold its output open
// before the wait for it gives up. The stop kills every process the call
// started, so only one that left the call's process group can hold it that
// long.
const stopGrace = 2 * time.Second

// WithContext returns a client whose every forked `gc` call ends when ctx
// does. Each call runs in a process group of its own, and once ctx is done the
// whole group is killed. gc runs bd as a child that writes to the call's own
// output, so a stop that killed gc alone would leave bd reading the store and
// the call waiting on it. A call that has not started by then does not start.
// The supervisor-API read is not a forked call and keeps its own timeout.
func (c *Client) WithContext(ctx context.Context) *Client {
	p := *c
	p.ctx = ctx
	return &p
}

// In returns a client pinned to the bead store at db, a store's .beads
// directory: every `gc bd` call it makes names that store with gc's own flag
// for it ([Client.ScopeFlag]), and none reads the supervisor API, whose bead
// route finds a bead by the city and its id rather than in the store named. An
// empty db pins nothing and returns c.
func (c *Client) In(db string) *Client {
	if db == "" {
		return c
	}
	p := *c
	p.pin = &pin{db: db}
	if p.rigs == nil {
		p.rigs = &rigList{}
	}
	p.httpc, p.baseURL, p.city = nil, "", nil
	return &p
}

// InScope is In for a caller that holds the store's scope flag, --rig=<name>
// or --city=<dir>, as one that read the city's rig list does: the client names
// the store at db by flag on each `gc bd` call, and no lookup runs. An empty
// flag is In.
func (c *Client) InScope(db, flag string) *Client {
	p := c.In(db)
	if p != c && flag != "" {
		p.pin.flag = flag
	}
	return p
}

// ScopeFlag is the gc flag a pinned client names its store with on each `gc
// bd` call, --rig=<name> for a rig's store and --city=<dir> for the city's own,
// for a command a caller prints to act in the same store. It is empty for a
// client pinned to no store, and for a pin that no rig's store or the city's
// is, on whose every `gc bd` call the client runs nothing ([Client.command]).
func (c *Client) ScopeFlag() string {
	if c.pin == nil {
		return ""
	}
	flag, err := c.scopeFlag()
	if err != nil {
		return ""
	}
	return flag
}

// scopeFlag is the flag that names the pinned store, resolved at the first call
// that needs it and kept once it resolves. A resolution that fails is not
// kept, so a later call tries again.
func (c *Client) scopeFlag() (string, error) {
	c.pin.mu.Lock()
	defer c.pin.mu.Unlock()
	if c.pin.flag != "" {
		return c.pin.flag, nil
	}
	flag, err := c.resolveScope(c.pin.db)
	if err != nil {
		return "", err
	}
	c.pin.flag = flag
	return flag, nil
}

// RigScope is the gc flag a gc bd call names a rig's store by, from the rig's
// row in gc rig list: its name, its path, and hq, which marks the city's own
// row. The city's store is named --city=<path>, since gc bd's --rig does not
// take the city's name, and any other rig's --rig=<name> (`gc help bd`). gc bd
// takes a store no other way: it refuses bd's flags that name a store by its
// path (bdOtherServiceRefusal in gascity's cmd/gc/bd_qualified_operand.go).
func RigScope(name, path string, hq bool) string {
	if hq {
		return "--city=" + path
	}
	return "--rig=" + name
}

// resolveScope is the gc flag that names the store at db, a .beads directory,
// which a relative db names from the working directory ([RigScope]). The
// session's environment names its own rig's store and the city's, as GC_RIG
// with GC_RIG_ROOT and as GC_CITY_PATH, so those resolve without a read. Any
// other store is looked up in the city's rig list, read once
// ([Client.cityRigs]). A store that no rig keeps and that is not the city's is
// one gc bd cannot reach, so the *ReadError names db.
func (c *Client) resolveScope(db string) (string, error) {
	want, err := filepath.Abs(db)
	if err != nil {
		return "", &ReadError{Reason: "the store at " + db + " is relative to a working directory that could not be read: " + err.Error()}
	}
	if rig, root := os.Getenv("GC_RIG"), os.Getenv("GC_RIG_ROOT"); rig != "" && root != "" && filepath.Join(root, ".beads") == want {
		return RigScope(rig, root, false), nil
	}
	if city := os.Getenv("GC_CITY_PATH"); city != "" && filepath.Join(city, ".beads") == want {
		return RigScope("", city, true), nil
	}
	rows, err := c.cityRigs()
	if err != nil {
		return "", &ReadError{Reason: "gc rig list did not name the rig whose store is " + db + ": " + err.Error()}
	}
	for _, r := range rows {
		if r.Path == "" || filepath.Join(r.Path, ".beads") != want {
			continue
		}
		if r.HQ || r.Name != "" {
			return RigScope(r.Name, r.Path, r.HQ), nil
		}
	}
	return "", &ReadError{Reason: "no rig of the city keeps its store at " + db + " and it is not the city's own, " +
		"so no gc bd call can name it: gc bd takes a store only by --rig <name> or --city <dir>"}
}

// rigListWait bounds the read of the city's rig list by the variable and the
// default that rig-map.sh and gascity.City.Rigs bound theirs by:
// GC_RIG_LIST_TIMEOUT's whole seconds, or two minutes when it is unset or
// empty. A value that is not a whole number of seconds above 0 is an error, as
// it is for them.
func rigListWait() (time.Duration, error) {
	v := os.Getenv("GC_RIG_LIST_TIMEOUT")
	if v == "" {
		return 2 * time.Minute, nil
	}
	n, err := strconv.ParseUint(v, 10, 32)
	if err != nil || n == 0 {
		return 0, fmt.Errorf("gc rig list was not run: GC_RIG_LIST_TIMEOUT=%q is not a whole number of seconds above 0", v)
	}
	return time.Duration(n) * time.Second, nil
}

// cityRigs is the city's rig list, read with `gc rig list --json` at the first
// lookup that needs it and kept for the client and its copies once it answers.
func (c *Client) cityRigs() ([]rigRow, error) {
	m := c.rigs
	if m == nil {
		return c.readRigs()
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.read {
		return m.rows, nil
	}
	rows, err := c.readRigs()
	if err != nil {
		return nil, err
	}
	m.rows, m.read = rows, true
	return rows, nil
}

// readRigs reads the city's rig list once, bounded by rigListWait.
func (c *Client) readRigs() ([]rigRow, error) {
	limit, err := rigListWait()
	if err != nil {
		return nil, err
	}
	parent := c.ctx
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithTimeout(parent, limit)
	defer cancel()
	var stderr bytes.Buffer
	cmd := c.WithContext(ctx).command("rig", "list", "--json")
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return nil, fmt.Errorf("it did not answer within %s", limit)
	}
	if err != nil {
		return nil, errors.New(failure(out, stderr.String()))
	}
	var list struct {
		Rigs []rigRow `json:"rigs"`
	}
	if err := json.Unmarshal(Scrub(out), &list); err != nil {
		return nil, fmt.Errorf("its answer did not decode: %w", err)
	}
	return list.Rigs, nil
}

// Where is the store gc resolves for this process, from its working directory
// and its environment, as `gc bd where --json` names it: the store's .beads
// directory. A read that fails or names no store returns a *ReadError. A reader
// that must answer from one store pins to it ([Client.In]), because gc routes
// an unpinned read that names a bead to the store holding that bead, which is
// another rig's when the bead is.
func (c *Client) Where() (string, error) {
	return c.where("", "bd", "where", "--json")
}

// where runs `gc <args>`, a `bd where --json` call, and returns the store it
// names, its .beads directory. A call that fails or names no store returns a
// *ReadError, which names id when the call routes one.
func (c *Client) where(id string, args ...string) (string, error) {
	var stderr bytes.Buffer
	cmd := c.command(args...)
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", &ReadError{ID: id, Reason: "gc bd where did not name the store: " + failure(out, stderr.String())}
	}
	var where struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal(Scrub(out), &where); err != nil || where.Path == "" {
		return "", &ReadError{ID: id, Reason: "gc bd where named no store"}
	}
	return where.Path, nil
}

// Prefix is the id prefix the store gives a bead it files: the store's
// issue_prefix setting, which bd's create mints an id from, read with `gc bd
// config get issue_prefix --json` from the store the client reads, less the
// trailing dash the create drops. The prefix `gc bd where` names is
// config.yaml's when that file sets one, and the create does not read it. A
// read that fails or names no prefix returns a *ReadError.
func (c *Client) Prefix() (string, error) {
	var stderr bytes.Buffer
	cmd := c.command("bd", "config", "get", "issue_prefix", "--json")
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", &ReadError{Reason: "gc bd config get did not read the store's issue prefix: " + failure(out, stderr.String())}
	}
	var setting struct {
		Value string `json:"value"`
	}
	if err := json.Unmarshal(Scrub(out), &setting); err != nil {
		return "", &ReadError{Reason: "gc bd config get did not decode: " + err.Error()}
	}
	prefix := strings.TrimSuffix(setting.Value, "-")
	if prefix == "" {
		return "", &ReadError{Reason: "the store sets no issue prefix"}
	}
	return prefix, nil
}

// StoreOf names the store gc routes a read of id to, its .beads directory, as
// `gc bd where --json <id>` names it. gc routes the id by its prefix whether or
// not the store holds the bead, so the answer is gc's own. ok is false when gc
// names no store for id, as for an id whose prefix no one store owns
// ([Client.named]). A gc that does not answer returns a *ReadError that names
// id.
func (c *Client) StoreOf(id string) (path string, ok bool, err error) {
	return c.named(id, "bd", "where", "--json", id)
}

// InRig reports whether a rig's store holds id: whether the store gc routes id
// to ([Client.StoreOf]) is another than the city's own ([Client.cityStore]). ok
// is false when gc names no store for id. A gc that does not answer returns a
// *ReadError that names id.
func (c *Client) InRig(id string) (rig, ok bool, err error) {
	path, ok, err := c.StoreOf(id)
	if err != nil || !ok {
		return false, ok, err
	}
	city, err := c.cityStore(id)
	if err != nil {
		return false, false, err
	}
	return path != city, true, nil
}

// cityStore is the city's own store, its .beads directory, as gc names it
// under an explicit --city, which pins the city's store whatever the working
// directory or GC_RIG would pick. The city is the folder `gc config show
// --json` prints as city_path, the city gc resolves for this process. A read
// that fails or names no city or store returns a *ReadError that names id.
func (c *Client) cityStore(id string) (string, error) {
	var stderr bytes.Buffer
	cmd := c.command("config", "show", "--json")
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", &ReadError{ID: id, Reason: "gc config show did not name the city: " + failure(out, stderr.String())}
	}
	var shown struct {
		CityPath string `json:"city_path"`
	}
	if err := json.Unmarshal(Scrub(out), &shown); err != nil || strings.TrimSpace(shown.CityPath) == "" {
		return "", &ReadError{ID: id, Reason: "gc config show named no city"}
	}
	return c.where(id, "--city="+shown.CityPath, "bd", "where", "--json")
}

// RigStore names the store of the rig called name, its .beads directory, as
// `gc bd --rig=<name> where --json` names it, for a client to pin to
// ([Client.In]). ok is false when gc names no store for the name
// ([Client.named]), as for a name no rig has, the city's own name among them,
// and for a rig the city's config binds to no folder. It is false for an empty
// name too, which gc reads as no --rig at all. A gc that does not answer
// returns a *ReadError.
func (c *Client) RigStore(name string) (path string, ok bool, err error) {
	if strings.TrimSpace(name) == "" {
		return "", false, nil
	}
	return c.named("", "bd", "--rig="+name, "where", "--json")
}

// named is the store gc names for args, a `bd where --json` call that routes an
// id or a rig, and whether it names one. gc fails that call when it routes the
// id or the rig to no store, and also when it cannot read the city at all, at
// the same exit. bd's where opens no store to name one, so a failed call names
// no store when gc still names the store it resolves for this process
// ([Client.Where]). Otherwise the call's own failure is returned, a *ReadError
// that names id.
func (c *Client) named(id string, args ...string) (path string, ok bool, err error) {
	path, err = c.where(id, args...)
	if err == nil {
		return path, true, nil
	}
	if _, werr := c.Where(); werr != nil {
		return "", false, err
	}
	return "", false, nil
}

// Route names the store a read that names none pins to, so that every read of
// it answers from the store gc routes the first bead to, as `gc bd where --json
// <id>` names it ([Client.StoreOf]). The store gc resolves for this process
// ([Client.Where]) answers when no bead is named, and when gc names no store for
// the first id, as for an id whose prefix no one store owns, since a read there
// finds only the beads that store holds: a bead it does not hold is one its read
// cannot answer, never another store's.
func (c *Client) Route(ids ...string) (string, error) {
	if len(ids) > 0 {
		if path, err := c.where(ids[0], "bd", "where", "--json", ids[0]); err == nil {
			return path, nil
		}
	}
	return c.Where()
}

// command is the `gc` command for args, a `bd` call, with a pinned client's
// store named ahead of the verb by its scope flag ([Client.ScopeFlag]). A call
// that names its own store with --rig or --city keeps it. A pin that no flag
// names fails the call before it runs: the command's Err is the lookup's
// *ReadError, which exec returns from Start without starting the command. A
// client with a context runs the call in its own process group and kills the
// group once the context is done ([Client.WithContext]).
func (c *Client) command(args ...string) *exec.Cmd {
	var unnamed error
	if c.pin != nil && len(args) > 0 && args[0] == "bd" && !namesScope(args[1:]) {
		if flag, err := c.scopeFlag(); err != nil {
			unnamed = err
		} else {
			args = append([]string{"bd", flag}, args[1:]...)
		}
	}
	var cmd *exec.Cmd
	if c.ctx == nil {
		cmd = exec.Command(c.bin, args...)
	} else {
		cmd = exec.CommandContext(c.ctx, c.bin, args...)
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
		cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
		cmd.WaitDelay = stopGrace
	}
	if unnamed != nil {
		cmd.Err = unnamed
	}
	return cmd
}

// namesScope reports whether args, a `gc bd` call's arguments after bd, name a
// store with gc's --rig or --city before any --, the part of the call gc reads
// them from (extractBdScopeFlags in gascity's cmd/gc/cmd_bd.go).
func namesScope(args []string) bool {
	for _, a := range args {
		if a == "--" {
			return false
		}
		if a == "--rig" || a == "--city" || strings.HasPrefix(a, "--rig=") || strings.HasPrefix(a, "--city=") {
			return true
		}
	}
	return false
}

// stopped is why the client's context stopped its calls, and nil while the
// context runs.
func (c *Client) stopped() error {
	if c.ctx == nil || c.ctx.Err() == nil {
		return nil
	}
	return context.Cause(c.ctx)
}

// New returns a Client whose cached read prefers the supervisor API when one is
// discoverable and enabled, and whose writes and other reads use the `gc` on
// PATH. Discovery is config-only and does not touch the network; an unreachable
// daemon shows up as a failed request at read time, which falls back.
func New() *Client {
	c := &Client{bin: "gc", rigs: &rigList{}}
	if base, ok := daemon.BaseURL(); ok {
		if path := daemon.CityPath(); path != "" {
			httpc := &http.Client{Timeout: daemonTimeout}
			c.baseURL = base
			c.httpc = httpc
			// The city's name is asked of the supervisor at the first bead
			// read that needs it, once for this client and the copies
			// WithContext makes.
			c.city = sync.OnceValues(func() (string, string) { return daemon.City(httpc, base, path) })
		}
	}
	return c
}

// daemonConfigured reports whether the supervisor-API read path is wired. All
// three fields move together in New, so any one of them being empty means the
// path is off and ShowCached goes straight to the subprocess.
func (c *Client) daemonConfigured() bool {
	return c.httpc != nil && c.baseURL != "" && c.city != nil
}

// Show reads one bead straight from `gc bd`, never the supervisor API: the
// authoritative read, which sees the latest write and carries the bead's
// notes. It is the read every bead read takes, unless [Client.ShowCached]'s
// contract lets the read take the cache. A bead that cannot be read — no implementation could answer,
// the payload did not decode, or the id resolved to nothing — returns nil, and
// every caller treats that as "refuse to act blind" rather than as an empty
// bead.
func (c *Client) Show(id string) *Bead { return c.showViaExec(id) }

// ShowCached reads one bead through the supervisor API when the daemon read
// path is on: a GET against the daemon's pooled Dolt connection, which neither
// forks nor opens a connection of its own. The daemon's cache can lag a fresh
// write, and its bead payload is Gas City's row rather than bd's. It carries
// no notes, no close time, no update time, no template flag, and no await type
// or await id, the fields that tell a human gate from another gate. Its status
// is open, in_progress or closed, with every other bd status, such as blocked
// or deferred, read as open. A bead at priority 2 has no priority, which
// PriorityInt reads as 0. Each dependency names its far bead by id alone. Each
// metadata value is a string, so a stored false reads "false" and a stored
// null "null" (specs/tk-ivqez0f/gas-city-search.md,
// specs/tk-kivj0my/gas-city-search.md). So its answer can differ from Show's.
//
// A read takes ShowCached only when each of these holds:
//   - The row carries every field the read uses.
//   - Nothing written, posted, dispatched or put to a person depends on the
//     cached answer.
//   - A fresh read from the store replaces the cached answer before anything
//     acts on the bead.
//
// Whether anything depends on a cached answer is judged by what every caller
// of the command or function that hands the answer on does with it, not by
// the read's own code. A command that only prints still decides a write when
// a caller writes a label from what it prints. This lists the callers to read:
//
//	git grep -n -F -e '<the command or function>'
//
// A call that takes ShowCached says why it may. A command or function that
// hands a cached answer on says so in its name or in a flag, so each of its
// callers takes the cache by name as well.
//
// Only a 200 that decodes to a bead is trusted; a non-200 (including a 404
// miss), a transport failure, or an undecodable body falls through to
// `gc bd show`, so whether a bead exists is always `gc bd`'s answer. When the
// daemon read path is off the read is Show's. A bead that cannot be read
// returns nil, as Show's does.
func (c *Client) ShowCached(id string) *Bead {
	if !c.daemonConfigured() {
		return c.showViaExec(id)
	}
	b, reason := c.showViaDaemon(id)
	if b != nil {
		c.logRoute("show "+id, "api", "")
		return b
	}
	c.logRoute("show "+id, "fallback", reason)
	return c.showViaExec(id)
}

// showViaExec reads one bead by forking `gc bd show --json`.
//
// The exit status is NOT consulted: the scripts read
// `gc bd show ... 2>/dev/null | scrub | jq -c '.[0] // empty'` with no
// pipefail, so a payload printed beside a non-zero exit is a bead there, and a
// port reads it the same way.
//
// `bd show --json` answers with an ARRAY when any id resolves and an OBJECT
// when none does, at rc=0 either way, so a non-array payload is a miss and not
// a parse bug.
func (c *Client) showViaExec(id string) *Bead {
	rows, ok := c.array(false, "bd", "show", id, "--json")
	if !ok || len(rows) == 0 {
		return nil
	}
	return &rows[0]
}

// array runs `gc <args>` and decodes the JSON array it prints. ok is false when
// stdout does not open with a JSON array: undecodable, empty, an object, or a
// bare null.
//
// strict is bd-lib.sh's bd_list contract, the `jq -e 'type == "array"'` test
// the scripts gate their list and dependency reads on. It refuses a non-zero
// exit whatever was printed beside it, because a store error mid-query (a dolt
// timeout) can print an empty or partial array and still exit 1. It refuses
// anything but whitespace after the array, because jq fails the whole stream
// on `[]garbage`: a caller that read the array ahead of the garbage would act
// on a view cut short. A second whole value fails too. jq -e passes `[] []`,
// but `gc bd list` prints one array, and picking one of two would be a guess.
//
// Without strict, neither the status nor what follows the array is consulted.
// That is how the scripts read `gc bd show`: `jq -c '.[0] // empty'`, its exit
// unread, prints the first array's row before it reaches what follows.
func (c *Client) array(strict bool, args ...string) ([]Bead, bool) {
	out, err := c.command(args...).Output()
	if err != nil {
		var ee *exec.ExitError
		if strict || !errors.As(err, &ee) {
			return nil, false
		}
	}
	dec := json.NewDecoder(bytes.NewReader(Scrub(out)))
	dec.UseNumber()
	var raw json.RawMessage
	if err := dec.Decode(&raw); err != nil || len(raw) == 0 || raw[0] != '[' {
		return nil, false
	}
	if strict {
		var rest json.RawMessage
		if err := dec.Decode(&rest); err != io.EOF {
			return nil, false
		}
	}
	rdec := json.NewDecoder(bytes.NewReader(raw))
	rdec.UseNumber()
	var rows []Bead
	if err := rdec.Decode(&rows); err != nil {
		return nil, false
	}
	return rows, true
}

// showViaDaemon reads one bead over the supervisor API, returning the bead on a
// trusted 200 or (nil, reason) on anything the caller should fall back from.
// The daemon serves ONE bead object (where `gc bd show` prints a one-element
// array), so the payload decodes directly into a Bead. Scrub and UseNumber run
// here too, for the same control-byte and number-fidelity reasons the
// subprocess path needs them. A 200 that decodes to a bead with no id is a miss
// (a problem+json body slipped past the status check), not a bead. The route
// names the city by the name the supervisor lists it under ([daemon.City]).
// When the listing does not answer, or names no city at the session's path, the
// read falls back with the listing's reason and asks no bead route.
func (c *Client) showViaDaemon(id string) (*Bead, string) {
	city, why := c.city()
	if why != "" {
		return nil, why
	}
	resp, err := c.httpc.Get(daemon.BeadURL(c.baseURL, city, id))
	if err != nil {
		return nil, "transport"
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, "status-" + strconv.Itoa(resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxDaemonBody))
	if err != nil {
		return nil, "read"
	}
	dec := json.NewDecoder(bytes.NewReader(Scrub(body)))
	dec.UseNumber()
	var b Bead
	if err := dec.Decode(&b); err != nil || b.ID == "" {
		return nil, "decode"
	}
	return &b, ""
}

// logRoute emits one read-routing line to stderr when GC_DEBUG is on, the proof
// an operator reads to confirm a read landed on the daemon (route=api) rather
// than forking bd (route=fallback). Quiet by default so the stderr contract the
// cadence callers read is unchanged, matching how `gc` gates its own route logs.
func (c *Client) logRoute(what, route, reason string) {
	if !gcDebug() {
		return
	}
	if reason != "" {
		fmt.Fprintf(os.Stderr, "gctk gcbd: %s route=%s reason=%s\n", what, route, reason)
		return
	}
	fmt.Fprintf(os.Stderr, "gctk gcbd: %s route=%s\n", what, route)
}

func gcDebug() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("GC_DEBUG"))) {
	case "", "0", "false", "no":
		return false
	default:
		return true
	}
}

// List runs `gc bd list <args>` and decodes the JSON array it prints, under the
// strict contract of bd-lib.sh's bd_list: ok is false on a non-zero exit, on
// output that is not an array, or on anything but whitespace after the array,
// so a caller refuses to act rather than reading a failed or partial read as an
// empty result. The rig-preface line rides stderr, so stdout is the payload. An
// empty selection is a well-formed `[]` at exit 0 — rows nil, ok true.
func (c *Client) List(args ...string) (rows []Bead, ok bool) {
	return c.array(true, append([]string{"bd", "list"}, args...)...)
}

// DepList runs `gc bd dep list <id> <args>` and decodes the JSON array of
// dependency rows it prints, under List's strict contract: a caller holds on a
// failed or unreadable probe rather than reading it as "no dependencies".
func (c *Client) DepList(id string, args ...string) (rows []Bead, ok bool) {
	return c.array(true, append([]string{"bd", "dep", "list", id}, args...)...)
}

// Blockers reads the `blocks` blockers of each bead named, open and closed, in
// one `gc bd show <ids...> --json`, under List's strict contract. A show row
// carries each edge's far bead, so one read answers a whole level of a walk over
// the edges. --brief-deps would shrink the answer, but it drops the far bead's
// await_type, and with it what tells a human gate from any other. ok is false when
// the read fails, when a bead named has no row, or when its edges do not decode,
// because a bead whose edges nothing read proves nothing about what holds it.
func (c *Client) Blockers(ids []string) (blockers map[string][]Bead, ok bool) {
	rows, ok := c.array(true, append(append([]string{"bd", "show"}, ids...), "--json")...)
	if !ok {
		return nil, false
	}
	blockers = make(map[string][]Bead, len(rows))
	for i := range rows {
		edges, ok := rows[i].blocksEdges()
		if !ok {
			return nil, false
		}
		blockers[rows[i].ID] = edges
	}
	for _, id := range ids {
		if _, read := blockers[id]; !read {
			return nil, false
		}
	}
	return blockers, true
}

// blocksEdges decodes a `gc bd show` row's dependencies and keeps the `blocks`
// ones, each the far bead of its edge. ok is false on a shape that does not read
// as those rows: an edge with no id or no type cannot be told from a blocker.
func (b *Bead) blocksEdges() (edges []Bead, ok bool) {
	if b.Dependencies == nil {
		return nil, true
	}
	raw, err := json.Marshal(b.Dependencies)
	if err != nil {
		return nil, false
	}
	var deps []Bead
	if err := json.Unmarshal(raw, &deps); err != nil {
		return nil, false
	}
	for i := range deps {
		if deps[i].ID == "" || deps[i].DependencyType == "" {
			return nil, false
		}
		if deps[i].DependencyType == "blocks" {
			edges = append(edges, deps[i])
		}
	}
	return edges, true
}

// ErrGuard is the error of an update whose --if-status or --if-assignee no
// longer held when bd checked it in the write's own transaction: bd wrote
// nothing and exited 13, its code for a guard alone refusing the write.
var ErrGuard = errors.New("the bead no longer has the status or assignee the write was guarded on")

// guardExit is bd update's exit when every failure is a stale guard.
const guardExit = 13

// Update runs one `gc bd update`, returning its combined output. Callers pass
// the whole transition in a single call: a partial write is the failure mode
// the atomic update exists to prevent. An update a guard refused returns an
// error that is ErrGuard, and still carries the exit.
func (c *Client) Update(id string, args ...string) (string, error) {
	full := append([]string{"bd", "update", id}, args...)
	cmd := c.command(full...)
	out, err := cmd.CombinedOutput()
	if err != nil && ExitCode(err) == guardExit {
		err = fmt.Errorf("%w: %w", ErrGuard, err)
	}
	return strings.TrimRight(string(out), "\n"), err
}

// Comment runs one `gc bd comment <id> --stdin` with text as its input,
// returning its combined output. gc bd hands bd its input and bd reads the
// comment's text from it (cmd/gc/cmd_bd.go; cmd/bd/comment.go), so a text that
// opens with a dash reaches bd as the comment, where bd would read an argument
// that opens with one as a flag.
func (c *Client) Comment(id, text string) (string, error) {
	cmd := c.command("bd", "comment", id, "--stdin")
	cmd.Stdin = strings.NewReader(text)
	out, err := cmd.CombinedOutput()
	return strings.TrimRight(string(out), "\n"), err
}

// AddEdge runs one `gc bd dep add <id> <target> --type=<typ>`, returning its
// combined output. bd keeps one edge type per pair of beads, so it refuses an
// edge onto a bead id already has an edge of another type onto.
func (c *Client) AddEdge(id, target, typ string) (string, error) {
	out, err := c.command("bd", "dep", "add", id, target, "--type="+typ).CombinedOutput()
	return strings.TrimRight(string(out), "\n"), err
}

// Unrelate runs one `gc bd dep unrelate <id> <other>`, returning its combined
// output.
func (c *Client) Unrelate(id, other string) (string, error) {
	out, err := c.command("bd", "dep", "unrelate", id, other).CombinedOutput()
	return strings.TrimRight(string(out), "\n"), err
}

// ResolveGate runs one `gc bd gate resolve <id> --reason <reason>`, returning
// its combined output.
func (c *Client) ResolveGate(id, reason string) (string, error) {
	out, err := c.command("bd", "gate", "resolve", id, "--reason", reason).CombinedOutput()
	return strings.TrimRight(string(out), "\n"), err
}

// Reopen runs one `gc bd reopen <id> --reason <reason>`, returning its
// combined output.
func (c *Client) Reopen(id, reason string) (string, error) {
	out, err := c.command("bd", "reopen", id, "--reason", reason).CombinedOutput()
	return strings.TrimRight(string(out), "\n"), err
}

// Create makes one `gc bd create --title <title> --json` with args, and
// returns the id its reply names. A create that exits non-zero, or exits 0
// with a reply that names no bead, returns an error that says why, and may
// still have filed the bead: bd answers a create whose commit result it lost
// (ErrCommitIndeterminate) with the same reply and exit 1 as a refusal, and gc
// bd exits 4, with bd's reply passed through, when bd fell back to a store
// whose writes do not persist (cmd/bd/create.go; cmd/gc/cmd_bd.go).
func (c *Client) Create(title string, args ...string) (string, error) {
	return c.file("create", "bead", append([]string{"bd", "create", "--title", title, "--json"}, args...))
}

// CreateGate makes one `gc bd gate create --type <typ> --await-id <awaitID>
// --blocks <blocks> --title <title> --json`, and returns the id of the gate
// its reply names. An error says why, and may still have filed the gate, as
// Create's may.
func (c *Client) CreateGate(typ, awaitID, blocks, title string) (string, error) {
	return c.file("gate create", "gate", []string{"bd", "gate", "create", "--type", typ, "--await-id", awaitID,
		"--blocks", blocks, "--title", title, "--json"})
}

// file runs full, bd's verb that files one noun, and returns the id its reply
// names, or an error that says why it names none.
func (c *Client) file(verb, noun string, full []string) (string, error) {
	cmd := c.command(full...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	id, said := createReply(out)
	if said == "" {
		said = strings.TrimSpace(stderr.String())
	}
	switch {
	case err != nil && said != "":
		return "", fmt.Errorf("bd's %s exited %d, so whether it filed the %s is unknown: %s", verb, ExitCode(err), noun, said)
	case err != nil:
		return "", fmt.Errorf("bd's %s exited %d, so whether it filed the %s is unknown: %w", verb, ExitCode(err), noun, err)
	case id == "" && said != "":
		return "", fmt.Errorf("bd's %s exited 0 and its reply named no %s, so whether it filed one is unknown: %s", verb, noun, said)
	case id == "":
		return "", fmt.Errorf("bd's %s exited 0 and its reply named no %s, so whether it filed one is unknown", verb, noun)
	}
	return id, nil
}

// createReply reads a `bd create --json` reply: the id of the bead it names, as
// an object or an array holding one, or the message of bd's error object,
// which says why the create failed and not whether it wrote.
func createReply(out []byte) (id, said string) {
	var v any
	if json.NewDecoder(bytes.NewReader(Scrub(out))).Decode(&v) != nil {
		return "", ""
	}
	if arr, ok := v.([]any); ok {
		if len(arr) == 0 {
			return "", ""
		}
		v = arr[0]
	}
	obj, ok := v.(map[string]any)
	if !ok {
		return "", ""
	}
	if s, ok := obj["id"].(string); ok && s != "" {
		return s, ""
	}
	if s, ok := obj["error"].(string); ok {
		return "", strings.TrimSpace(s)
	}
	return "", ""
}

// ExitCode reports the exit status behind an Update error. A command that could
// not be run at all reports 127, which is the status a shell caller would have
// seen for the same failure.
func ExitCode(err error) int {
	if err == nil {
		return 0
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return ee.ExitCode()
	}
	return 127
}
