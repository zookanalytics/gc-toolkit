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
	"unicode"

	"github.com/pelletier/go-toml/v2"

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
// it a template.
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
	Design       any            `json:"design"`
	Acceptance   any            `json:"acceptance_criteria"`
	Priority     any            `json:"priority"`
	Labels       any            `json:"labels"`
	CreatedAt    any            `json:"created_at"`
	UpdatedAt    any            `json:"updated_at"`
	Ephemeral    any            `json:"ephemeral"`
	NoHistory    any            `json:"no_history"`
	IsTemplate   any            `json:"is_template"`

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

// DesignString returns `.design // "" | tostring`.
func (b *Bead) DesignString() string { return jqString(b.Design) }

// AcceptanceString returns `.acceptance_criteria // "" | tostring`.
func (b *Bead) AcceptanceString() string { return jqString(b.Acceptance) }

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
func (b *Bead) PriorityInt() int {
	switch t := b.Priority.(type) {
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
// which case ShowCached reads straight through bin. db is the store a pinned
// client names on every call ([Client.In]), empty for the store gc resolves.
// ctx ends every call the client forks ([Client.WithContext]), and is nil for
// a client whose calls run to their end.
type Client struct {
	bin     string
	httpc   *http.Client
	baseURL string
	city    func() (name, why string)
	db      string
	ctx     context.Context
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
// directory: every `gc bd` call it makes names that store with bd's own --db
// flag, and none reads the supervisor API, whose bead route finds a bead by the
// city and its id rather than in the store named. An empty db pins nothing and
// returns c.
func (c *Client) In(db string) *Client {
	if db == "" {
		return c
	}
	p := *c
	p.db = db
	p.httpc, p.baseURL, p.city = nil, "", nil
	return &p
}

// Where is the store gc resolves for this process, from its working directory
// and its environment, as `gc bd where --json` names it: the store's .beads
// directory and its bead prefix. A read that fails or names no store returns a
// *ReadError. A reader that must answer from one store pins to it
// ([Client.In]), because gc routes an unpinned read that names a bead to the
// store holding that bead, which is another rig's when the bead is.
func (c *Client) Where() (path, prefix string, err error) {
	var stderr bytes.Buffer
	cmd := c.command("bd", "where", "--json")
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", "", &ReadError{Reason: "gc bd where did not name the store: " + failure(out, stderr.String())}
	}
	var where struct {
		Path   string `json:"path"`
		Prefix string `json:"prefix"`
	}
	if err := json.Unmarshal(Scrub(out), &where); err != nil || where.Path == "" {
		return "", "", &ReadError{Reason: "gc bd where named no store"}
	}
	return where.Path, where.Prefix, nil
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

// configuredRig is one store the city's config names, a rig's or the city's
// own: its name, its bead prefix, and the folder its .beads directory sits
// under.
type configuredRig struct {
	Name   string `json:"Name"`
	Prefix string `json:"Prefix"`
	Path   string `json:"Path"`
}

// rigs is each store the city's config names, as `gc config show --json`
// prints it from the city's files: the city's own store, in the folder the
// config is read from, under the city's name and prefix, then each rig's under
// its [[rigs]] entry. The city's name and prefix are the ones .gc/site.toml
// binds, where it binds them, and otherwise [workspace]'s ([siteIdentity]). A
// rig folder the config gives as a relative path is under the city's folder,
// as Gas City's resolveRigPaths (cmd/gc/beads_provider_lifecycle.go at
// gastownhall/gascity f5302d1dcf) takes it, so no store's folder depends on
// the directory the caller runs in. A prefix the config leaves unset is the one
// Gas City derives from the name ([derivedPrefix]), as Rig.EffectivePrefix and
// EffectiveHQPrefix do. A config or site binding that does not read or decode
// returns a *ReadError, which names id when the config was read to route one.
func (c *Client) rigs(id string) ([]configuredRig, error) {
	var stderr bytes.Buffer
	cmd := c.command("config", "show", "--json")
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, &ReadError{ID: id, Reason: "gc config show did not name the stores: " + failure(out, stderr.String())}
	}
	var shown struct {
		CityPath string `json:"city_path"`
		Config   *struct {
			Workspace configuredRig   `json:"Workspace"`
			Rigs      []configuredRig `json:"Rigs"`
		} `json:"config"`
	}
	if err := json.Unmarshal(Scrub(out), &shown); err != nil {
		return nil, &ReadError{ID: id, Reason: "gc config show did not decode: " + err.Error()}
	}
	if shown.Config == nil {
		return nil, &ReadError{ID: id, Reason: "gc config show printed no config"}
	}
	city := shown.Config.Workspace
	city.Path = shown.CityPath
	name, prefix, err := siteIdentity(shown.CityPath)
	if err != nil {
		return nil, &ReadError{ID: id, Reason: "the city's site binding did not read: " + err.Error()}
	}
	if name != "" {
		city.Name = name
	}
	if prefix != "" {
		city.Prefix = prefix
	}
	rigs := append([]configuredRig{city}, shown.Config.Rigs...)
	for i := range rigs {
		if strings.TrimSpace(rigs[i].Path) != "" && !filepath.IsAbs(rigs[i].Path) {
			rigs[i].Path = filepath.Join(shown.CityPath, rigs[i].Path)
		}
		if rigs[i].Prefix == "" {
			rigs[i].Prefix = derivedPrefix(rigs[i].Name)
		}
	}
	return rigs, nil
}

// siteIdentity is the city's name and prefix that .gc/site.toml under cityPath
// binds, each empty where it binds none, as both are in a city with no such
// file. Gas City takes each ahead of the one city.toml's [workspace] sets
// (applyWorkspaceIdentityBinding in internal/config/site_binding.go at
// gastownhall/gascity f5302d1dcf), but `gc config show` prints one that
// city.toml still sets, a place Gas City warns is legacy, in place of the bound
// one (configForDisplay in cmd/gc/cmd_config.go).
func siteIdentity(cityPath string) (name, prefix string, err error) {
	raw, err := os.ReadFile(filepath.Join(cityPath, ".gc", "site.toml"))
	if errors.Is(err, os.ErrNotExist) {
		return "", "", nil
	}
	if err != nil {
		return "", "", err
	}
	var site struct {
		Name   string `toml:"workspace_name"`
		Prefix string `toml:"workspace_prefix"`
	}
	if err := toml.Unmarshal(raw, &site); err != nil {
		return "", "", err
	}
	return strings.TrimSpace(site.Name), strings.TrimSpace(site.Prefix), nil
}

// derivedPrefix is the bead prefix Gas City derives from a rig's or the city's
// name when the config sets none (DeriveBeadsPrefix and splitCompoundWord in
// internal/config/config.go at gastownhall/gascity f5302d1dcf). It drops a -py
// or -go suffix and splits the name at each - and _, or, when that leaves one
// word, wherever a capital follows a character that is not one. Two or more
// parts give the first letter of each, and one gives the name itself when it
// is three letters or fewer and its first two otherwise, all lowercased.
func derivedPrefix(name string) string {
	name = strings.TrimSuffix(name, "-py")
	name = strings.TrimSuffix(name, "-go")
	parts := strings.FieldsFunc(name, func(r rune) bool { return r == '-' || r == '_' })
	if len(parts) == 1 {
		parts = splitCompound(parts[0])
	}
	if len(parts) >= 2 {
		var b strings.Builder
		for _, p := range parts {
			if p != "" {
				b.WriteByte(p[0])
			}
		}
		return strings.ToLower(b.String())
	}
	if len(name) <= 3 {
		return strings.ToLower(name)
	}
	return strings.ToLower(name[:2])
}

// splitCompound splits a word wherever a capital follows a character that is
// not one, so "GasCity" is "Gas" and "City".
func splitCompound(word string) []string {
	runes := []rune(word)
	var parts []string
	start := 0
	for i := 1; i < len(runes); i++ {
		if unicode.IsUpper(runes[i]) && !unicode.IsUpper(runes[i-1]) {
			parts = append(parts, string(runes[start:i]))
			start = i
		}
	}
	return append(parts, string(runes[start:]))
}

// StoreOf names the store whose bead prefix begins id, the longest such prefix
// when several do, from the stores the city's config names ([Client.rigs]),
// the city's among them: the store gc routes a read of id to when the read
// names no store. ok is false when no store's prefix begins id. A config that
// does not read or decode returns a *ReadError.
func (c *Client) StoreOf(id string) (path string, ok bool, err error) {
	rigs, err := c.rigs(id)
	if err != nil {
		return "", false, err
	}
	i, ok := holder(rigs, id)
	if !ok {
		return "", false, nil
	}
	return filepath.Join(rigs[i].Path, ".beads"), true, nil
}

// InRig reports whether a rig's store holds id: whether the store whose bead
// prefix begins id, the longest such prefix when several do ([Client.StoreOf]),
// is a rig's and not the city's own, which the city's config names first
// ([Client.rigs]). ok is false when no store's prefix begins id. A config that
// does not read or decode returns a *ReadError.
func (c *Client) InRig(id string) (rig, ok bool, err error) {
	rigs, err := c.rigs(id)
	if err != nil {
		return false, false, err
	}
	i, ok := holder(rigs, id)
	return ok && i > 0, ok, nil
}

// holder is the index among rigs of the store whose bead prefix begins id, the
// longest such prefix when several do and the first of those when they tie. ok
// is false when no store's prefix begins id.
func holder(rigs []configuredRig, id string) (i int, ok bool) {
	i = -1
	for j, r := range rigs {
		if r.Prefix == "" || r.Path == "" || !strings.HasPrefix(id, r.Prefix+"-") {
			continue
		}
		if i < 0 || len(r.Prefix) > len(rigs[i].Prefix) {
			i = j
		}
	}
	return i, i >= 0
}

// RigStore names the store of the rig called name, from the stores the city's
// config names ([Client.rigs]), the city's among them: the rig's .beads
// directory, which a read pinned there names with bd's --db. ok is false when
// no rig has that name. A config that does not read or decode returns a
// *ReadError.
func (c *Client) RigStore(name string) (path string, ok bool, err error) {
	rigs, err := c.rigs("")
	if err != nil {
		return "", false, err
	}
	for _, r := range rigs {
		if r.Name == name && r.Path != "" {
			return filepath.Join(r.Path, ".beads"), true, nil
		}
	}
	return "", false, nil
}

// Route names the store a read that names none pins to, so that every read of
// it answers from the store gc routes the first bead to: the store gc resolves
// for this process when no bead is named or its prefix begins the first id,
// else the store whose prefix does ([Client.StoreOf]). The resolved store
// answers when no store's prefix begins the id, and when the city's config
// does not read, since a read there finds only the beads that store holds: a
// bead it does not hold is one its read cannot answer, never another store's.
// Only a read about a bead in another store than the one resolved here reads
// the city's config.
func (c *Client) Route(ids ...string) (string, error) {
	path, prefix, err := c.Where()
	if err != nil {
		return "", err
	}
	if len(ids) == 0 || (prefix != "" && strings.HasPrefix(ids[0], prefix+"-")) {
		return path, nil
	}
	if other, ok, err := c.StoreOf(ids[0]); err == nil && ok {
		return other, nil
	}
	return path, nil
}

// command is the `gc` command for args, a `bd` call, with a pinned client's
// store named ahead of the verb, where bd reads its global flags. A call that
// names its own store keeps it. A client with a context runs the call in its
// own process group and kills the group once the context is done
// ([Client.WithContext]).
func (c *Client) command(args ...string) *exec.Cmd {
	if c.db != "" && len(args) > 0 && args[0] == "bd" && !slices.Contains(args, "--db") {
		args = append([]string{"bd", "--db", c.db}, args[1:]...)
	}
	if c.ctx == nil {
		return exec.Command(c.bin, args...)
	}
	cmd := exec.CommandContext(c.ctx, c.bin, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = stopGrace
	return cmd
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
	c := &Client{bin: "gc"}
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
