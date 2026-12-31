package gascity

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// RosterWait bounds each read of the city's roster, of its config's named
// sessions and of its name. A caller asks them while someone waits, such as an
// operator at operator-intake.sh's choice of path or a session whose context
// was just compacted, so a read that hangs ends as one that did not answer.
const RosterWait = 15 * time.Second

// RigListWait bounds each read of the city's rig list when GC_RIG_LIST_TIMEOUT
// sets none. rig-map.sh bounds its read by the same variable and default, which
// cut off a gc that never answers and so sit far above what the listing takes
// on a loaded host (docs/bead-store-resolution.md, "Reading the rig map").
const RigListWait = 120 * time.Second

// Agent is one agent the city's roster names (`gc agent list --json`): the name
// an assignee matches it by, its own name, the rig directory it serves, empty
// for a city agent, its scope, and whether it is suspended.
type Agent struct {
	QualifiedName string `json:"qualified_name"`
	Name          string `json:"name"`
	Dir           string `json:"dir"`
	Scope         string `json:"scope"`
	Suspended     bool   `json:"suspended"`
}

// NamedSession is one named session the city's merged config lists
// (`gc config show --json`, config.NamedSessions): the name it is configured
// under, empty when it goes by its template's, the agent template it runs, and
// the rig directory it serves, empty for a city session.
type NamedSession struct {
	Name     string `json:"Name"`
	Template string `json:"Template"`
	Dir      string `json:"Dir"`
}

// Address is the roster agent the named session runs and the identity Gas City
// addresses the session by, which its mailbox answers to whether or not it has
// a session yet. The identity is [<dir>/][<binding>.]<name or template>, and
// gc config show prints no binding. The agent the session runs has the
// qualified name [<dir>/][<binding>.]<template>, so the identity is that
// qualified name, with the template at its end swapped for the session's own
// name when it has one (NamedSession.QualifiedName and TemplateQualifiedName in
// internal/config/config.go, and FindNamedSessionSpec in
// internal/session/named_config.go, at gastownhall/gascity 5568fd28150e). The
// agent is the one in the session's directory that the template names, by its
// name or, for a template that carries its binding, by its qualified name. A
// roster that names no such agent, or more than one, is an error.
func (n NamedSession) Address(roster []Agent) (Agent, string, error) {
	qualified := n.Template
	if n.Dir != "" {
		qualified = n.Dir + "/" + n.Template
	}
	var found []Agent
	for _, a := range roster {
		if a.Dir == n.Dir && (a.Name == n.Template || a.QualifiedName == qualified) {
			found = append(found, a)
		}
	}
	where := "the city"
	if n.Dir != "" {
		where = "rig " + n.Dir
	}
	switch len(found) {
	case 0:
		return Agent{}, "", fmt.Errorf("the named session of %s in %s runs no agent the roster names, so its address is not known", n.Template, where)
	case 1:
	default:
		names := make([]string, len(found))
		for i, a := range found {
			names[i] = a.QualifiedName
		}
		return Agent{}, "", fmt.Errorf("the named session of %s in %s could run any of the agents %s, so its address is not known", n.Template, where, strings.Join(names, ", "))
	}
	a := found[0]
	if n.Name == "" {
		return a, a.QualifiedName, nil
	}
	return a, strings.TrimSuffix(a.QualifiedName, n.Template) + n.Name, nil
}

// Rig is one rig `gc rig list --json` names, the city's HQ among them: its
// name, the path its checkout and .beads sit under, its bead prefix, whether
// it is the HQ or suspended, and its default_sling_target, empty when it names
// none. A sling that names no target sends a bead of the rig to that agent,
// unless the rig names a list of them in default_sling_targets (RigListItem in
// cmd/gc/cmd_rig.go, and inferSling1ArgTarget in cmd/gc/cmd_sling.go, at
// gastownhall/gascity 70e9d041ee).
type Rig struct {
	Name               string `json:"name"`
	Path               string `json:"path"`
	Prefix             string `json:"prefix"`
	HQ                 bool   `json:"hq"`
	Suspended          bool   `json:"suspended"`
	DefaultSlingTarget string `json:"default_sling_target"`
}

// Store is the rig's bead store, the .beads directory under its path, which a
// read pinned there names with bd's --db.
func (r Rig) Store() string { return filepath.Join(r.Path, ".beads") }

// StoreRig is the rig in rigs whose store holds bead id, the city's HQ among
// them: the rig whose bead prefix begins id, the longest such prefix when
// several do, and false when no rig's prefix begins id.
func StoreRig(rigs []Rig, id string) (Rig, bool) {
	var best Rig
	for _, r := range rigs {
		if r.Prefix != "" && strings.HasPrefix(id, r.Prefix+"-") && len(r.Prefix) > len(best.Prefix) {
			best = r
		}
	}
	return best, best.Prefix != ""
}

// Reads reports whether the agent's hook reads the store that holds bead id,
// by Gas City's rule: an agent scoped to the city reads every store, one that
// serves no rig reads the city's own, and one scoped to a rig reads that rig's
// store alone (AgentReachesWorkflowStore in internal/agentutil/resolve.go, at
// gastownhall/gascity 3c70df0574). rigs names the store that holds id
// (StoreRig), so a bead no rig's prefix begins is read by city agents alone.
// It takes an agent's rig to be the rig its dir names, where Gas City also
// resolves a dir written as a rig's path (ConfiguredRigName in
// internal/workdir/workdir.go). For an agent whose dir is not a rig's name,
// Reads answers false on every store, so a check through it refuses that agent
// when asked and sends it nothing.
func (a Agent) Reads(rigs []Rig, id string) bool {
	if a.Scope == "city" {
		return true
	}
	rig, ok := StoreRig(rigs, id)
	switch {
	case !ok:
		return false
	case a.Dir == "":
		return rig.HQ
	}
	return rig.Name == a.Dir
}

// ReadsWhere is the store the agent's hook reads, in words, by the rule Reads
// applies.
func (a Agent) ReadsWhere() string {
	switch {
	case a.Scope == "city":
		return "every store"
	case a.Dir == "":
		return "the city's own store"
	}
	return "rig " + a.Dir + "'s store"
}

// Reaching is each agent in roster whose own name is name and whose hook reads
// the store that holds bead id (Agent.Reads), once each, in the roster's
// order.
func Reaching(roster []Agent, rigs []Rig, name, id string) []Agent {
	var out []Agent
	for _, a := range roster {
		if a.Name == name && a.Reads(rigs, id) && !slices.ContainsFunc(out, func(b Agent) bool { return b.QualifiedName == a.QualifiedName }) {
			out = append(out, a)
		}
	}
	return out
}

// Agents reads the city's roster, bounded by RosterWait. A read that fails,
// runs out of time or answers with no list of agents is an error.
func (c *City) Agents() ([]Agent, error) {
	out, err := c.readBounded(RosterWait, c.bin, "agent", "list", "--json")
	if err != nil {
		return nil, fmt.Errorf("gc agent list did not read the city's roster: %v", err)
	}
	var list struct {
		Agents *[]Agent `json:"agents"`
	}
	if err := json.Unmarshal(out, &list); err != nil {
		return nil, fmt.Errorf("gc agent list's answer did not decode: %v", err)
	}
	if list.Agents == nil {
		return nil, errors.New("gc agent list answered with no list of agents")
	}
	return *list.Agents, nil
}

// NamedSessions reads the named sessions the city's merged config lists, once
// per process, bounded by RosterWait. A read that fails, runs out of time or
// answers with no list of them is an error.
func (c *City) NamedSessions() ([]NamedSession, error) {
	c.namedOnce.Do(func() { c.named, c.namedErr = c.readNamed() })
	return c.named, c.namedErr
}

func (c *City) readNamed() ([]NamedSession, error) {
	out, err := c.readBounded(RosterWait, c.bin, "config", "show", "--json")
	if err != nil {
		return nil, fmt.Errorf("gc config show did not read the city's config: %v", err)
	}
	var shown struct {
		Config struct {
			NamedSessions *[]NamedSession `json:"NamedSessions"`
		} `json:"config"`
	}
	if err := json.Unmarshal(out, &shown); err != nil {
		return nil, fmt.Errorf("gc config show's answer did not decode: %v", err)
	}
	if shown.Config.NamedSessions == nil {
		return nil, errors.New("gc config show answered with no list of named sessions")
	}
	return *shown.Config.NamedSessions, nil
}

// Rigs reads the rigs `gc rig list --json` names, once per process, bounded by
// GC_RIG_LIST_TIMEOUT's whole seconds, or by RigListWait when it is unset or
// empty. A read that fails, runs out of time or answers with no list of rigs is
// an error, and so is a GC_RIG_LIST_TIMEOUT that is not a whole number of
// seconds above 0, which rig-map.sh refuses too.
func (c *City) Rigs() ([]Rig, error) {
	c.rigsOnce.Do(func() { c.rigs, c.rigsErr = c.readRigs() })
	return c.rigs, c.rigsErr
}

func (c *City) readRigs() ([]Rig, error) {
	limit, err := rigListWait()
	if err != nil {
		return nil, err
	}
	out, err := c.readBounded(limit, c.bin, "rig", "list", "--json")
	if err != nil {
		return nil, fmt.Errorf("gc rig list did not read the city's rigs: %v", err)
	}
	var list struct {
		Rigs *[]Rig `json:"rigs"`
	}
	if err := json.Unmarshal(out, &list); err != nil {
		return nil, fmt.Errorf("gc rig list's answer did not decode: %v", err)
	}
	if list.Rigs == nil {
		return nil, errors.New("gc rig list answered with no list of rigs")
	}
	return *list.Rigs, nil
}

// rigListWait is the bound Rigs reads the list under.
func rigListWait() (time.Duration, error) {
	v := os.Getenv("GC_RIG_LIST_TIMEOUT")
	if v == "" {
		return RigListWait, nil
	}
	n, err := strconv.ParseUint(v, 10, 32)
	if err != nil || n == 0 {
		return 0, fmt.Errorf("gc rig list was not run: GC_RIG_LIST_TIMEOUT=%q is not a whole number of seconds above 0", v)
	}
	return time.Duration(n) * time.Second, nil
}

// Session is one session `gc session list --json` lists, which with no --state
// is every session that has not closed (sessionListJSONRow in
// cmd/gc/cmd_session.go at gastownhall/gascity c7eb6d2f43). Each of ID, Name,
// SessionName, Alias and AgentName is an identity a bead can name the session
// by, and is empty when the row carries none. Provider is the agent the session
// runs, such as claude or codex, and is empty for a session that runs a command
// of its own in place of an agent, as the control-dispatcher does. LastActive
// is when its pane last printed, zero when it has not printed or the row's time
// does not read.
type Session struct {
	ID          string
	Name        string
	Template    string
	Provider    string
	Rig         string
	State       string
	Alias       string
	AgentName   string
	SessionName string
	CreatedAt   time.Time
	LastActive  time.Time
}

// sessionRow is the row as gc prints it: last_active is RFC 3339 in UTC, or
// "" when the session has not been active (sessionListLastActive there).
type sessionRow struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Template    string    `json:"template"`
	Provider    string    `json:"provider"`
	Rig         string    `json:"rig"`
	State       string    `json:"state"`
	Alias       string    `json:"alias"`
	AgentName   string    `json:"agent_name"`
	SessionName string    `json:"session_name"`
	CreatedAt   time.Time `json:"created_at"`
	LastActive  string    `json:"last_active"`
}

// Named is each session in list that name names, in the list's order, by any
// form a claim's assignee takes: the session's id, its session name, or its
// alias or the end of one, which an agent address is.
func Named(list []Session, name string) []Session {
	var out []Session
	for _, s := range list {
		if s.Alias == name || (s.Alias != "" && strings.HasSuffix(s.Alias, name)) || s.SessionName == name || s.ID == name {
			out = append(out, s)
		}
	}
	return out
}

// Handle is the name a nudge or a cancel addresses the session by: its id,
// else its session name, else its alias.
func (s Session) Handle() string {
	switch {
	case s.ID != "":
		return s.ID
	case s.SessionName != "":
		return s.SessionName
	}
	return s.Alias
}

// Sessions reads `gc session list --json` once. A read that fails, or prints
// no JSON object carrying a sessions list, is an error, never an empty list.
func (c *City) Sessions(ctx context.Context) ([]Session, error) {
	b := c.runBounded(ctx, c.bin, "session", "list", "--json")
	if f := b.Failure(); f != "" {
		return nil, fmt.Errorf("gc session list did not read: %s", f)
	}
	var list struct {
		Sessions *[]sessionRow `json:"sessions"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(b.Stdout)), &list); err != nil || list.Sessions == nil {
		return nil, fmt.Errorf("gc session list printed no session list that reads: %s", clipLine(b.Stdout))
	}
	out := make([]Session, 0, len(*list.Sessions))
	for _, r := range *list.Sessions {
		s := Session{ID: r.ID, Name: r.Name, Template: r.Template, Provider: r.Provider, Rig: r.Rig, State: r.State,
			Alias: r.Alias, AgentName: r.AgentName, SessionName: r.SessionName, CreatedAt: r.CreatedAt.UTC()}
		if t, err := time.Parse(time.RFC3339, r.LastActive); err == nil {
			s.LastActive = t.UTC()
		}
		out = append(out, s)
	}
	return out, nil
}

// ShowFormula runs one `gc formula show <name>`, which exits 0 only for a
// formula the city resolves.
func (c *City) ShowFormula(name string) Result {
	return c.run(c.bin, "formula", "show", name)
}

// RequiredVars reads the formula from one `gc formula show <name> --json`
// and names each var a pour must be given: one the formula marks required that
// has neither a default nor a rig's default. A formula the city does not
// resolve, or an answer that does not read as a formula, is an error. A formula
// whose answer carries no vars declares none, since Gas City leaves an empty
// list out (formulaShowJSON's vars,omitempty, in cmd/gc/cmd_formula.go at
// gastownhall/gascity 4c5fb30a5f). The read is bounded by RosterWait.
func (c *City) RequiredVars(name string) ([]string, error) {
	out, err := c.readBounded(RosterWait, c.bin, "formula", "show", name, "--json")
	if err != nil {
		return nil, err
	}
	var shown struct {
		OK   bool `json:"ok"`
		Vars []struct {
			Name       string  `json:"name"`
			Default    *string `json:"default"`
			RigDefault *string `json:"rig_default"`
			Required   bool    `json:"required"`
		} `json:"vars"`
	}
	if err := json.Unmarshal(out, &shown); err != nil || !shown.OK {
		return nil, fmt.Errorf("gc formula show %s printed no formula that reads: %s", name, clipLine(string(out)))
	}
	var need []string
	for _, v := range shown.Vars {
		if v.Required && v.Default == nil && v.RigDefault == nil {
			need = append(need, v.Name)
		}
	}
	return need, nil
}

// FormulaSteps reads the formula from one `gc formula show <name> --json`,
// with --rig when rig names one, so the formula is the one that rig's pours
// resolve, a pack's same-named formula included, and with --city naming the
// city's root when it names none, so the formula is the city's own. gc reads
// GC_RIG, which every agent the controller starts carries, or the directory it
// runs in for a rig when neither flag is given, and --city pins the city's
// scope (resolveFormulaScope in cmd/gc/cmd_formula.go, at gastownhall/gascity
// main 87b5ad1df1a6). It returns the metadata table each of the formula's steps
// declares (formulaStepJSON's metadata, in cmd/gc/cmd_formula.go at
// gastownhall/gascity ed1c7c6355), which a pour copies onto each step's bead
// (stepToBead in internal/molecule/molecule.go). A step that declares none has
// a nil table. A formula the city does not resolve, a city root that cannot be
// named, or an answer that does not read as a formula, is an error. The read
// is bounded by RosterWait.
func (c *City) FormulaSteps(rig, name string) ([]map[string]string, error) {
	args := []string{"formula", "show", name, "--json"}
	if rig != "" {
		args = append(args, "--rig", rig)
	} else {
		root, err := c.CityRoot()
		if err != nil {
			return nil, err
		}
		args = append(args, "--city", root)
	}
	out, err := c.readBounded(RosterWait, c.bin, args...)
	if err != nil {
		return nil, err
	}
	var shown struct {
		OK    bool `json:"ok"`
		Steps []struct {
			Metadata map[string]string `json:"metadata"`
		} `json:"steps"`
	}
	if err := json.Unmarshal(out, &shown); err != nil || !shown.OK {
		return nil, fmt.Errorf("gc formula show %s printed no formula that reads: %s", name, clipLine(string(out)))
	}
	steps := make([]map[string]string, 0, len(shown.Steps))
	for _, st := range shown.Steps {
		steps = append(steps, st.Metadata)
	}
	return steps, nil
}

// readBounded runs one of gc's reads with a time limit and returns what it
// printed on standard output, the answer to decode. gc prints a config warning
// on standard error and still exits 0 with its whole answer (doAgentList hands
// its stderr to the config load's warnings, in cmd/gc/cmd_agent.go at
// gastownhall/gascity 191c6b5b8b), so standard error is read only to say why a
// read that exits non-zero failed. It runs through runBounded: once limit
// passes, the command's whole process group is killed and the read says it did
// not answer in time, and a stop this process is sent kills the group too.
func (c *City) readBounded(limit time.Duration, bin string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	out := c.runBounded(ctx, bin, args...)
	switch {
	case errors.Is(out.Err, ErrDeadline):
		return nil, fmt.Errorf("%s did not answer within %s", bin+" "+args[0]+" "+args[1], limit)
	case out.Err != nil:
		return nil, out.Err
	case out.Code != 0:
		return nil, errors.New(Result{Code: out.Code, Output: out.Stdout + "\n" + out.Stderr}.why())
	}
	return []byte(out.Stdout), nil
}

// clipLine is output in one line of at most 200 bytes, for a message that
// shows what a read printed in place of what it should have.
func clipLine(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if s == "" {
		return "it printed nothing"
	}
	if len(s) <= 200 {
		return s
	}
	cut := 200
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + "…"
}
