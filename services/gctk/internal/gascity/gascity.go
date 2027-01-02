// Package gascity is gctk's runtime adapter: Gas City as gctk reaches it apart
// from its store, which internal/gcbd reaches (docs/gctk-architecture.md, "The
// adapters"). It runs `gc sling`, reads the formula a sling to an agent pours
// when it names none, reads the city's roster, its named sessions, its
// session list, its rigs and whether a formula resolves, wakes and nudges a
// session, reads a session's unread mail and the nudges still to be delivered
// to it, names the city's root and the settings file its Claude sessions
// start with, runs the pack's scripts that ask a person, runs gc doctor, and
// reads and records the city's events. A domain reaches them only through
// Runtime, or through an interface of its own that City meets. City is the
// city gctk runs in, and gascity/fake records what a domain asked and answers
// as its test says, so a domain's rules are tested in Go with no Gas City. It
// also states Gas City's dispatch holds (hold.go), the one rule of them each
// domain asks. It reads the city's name as Gas City prints it in a session's
// beacon.
package gascity

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/pelletier/go-toml/v2"
)

// Runtime is Gas City as one gctk process reaches it.
type Runtime interface {
	// Sling runs one `gc sling` and returns what it answered.
	Sling(s Sling) SlingResult
	// Cook runs one `gc formula cook --attach` and returns what it answered.
	Cook(c Cook) CookResult
	// DefaultFormula is the formula sling s pours when it names none: the
	// default sling formula the city's config gives the agent s.Target
	// addresses, its own or else the one its pack's [agent_defaults] gives it.
	// It is empty when that agent has neither, and an error when the answer
	// does not read or no agent in the config answers to s.Target. It reads
	// s.Rig, s.Target and s.Bead.
	DefaultFormula(s Sling) (string, error)
	// Wake runs one `gc session wake <session>` and returns what it answered.
	Wake(session string) Result
	// Nudge runs one `gc session nudge <session> <message>` and returns what it
	// answered.
	Nudge(session, message string) Result
	// Script runs one of the pack's scripts, by its file name in the pack's
	// scripts directory, and returns what it answered.
	Script(name string, args ...string) Result
	// CityRoot is the city's root directory, the one that holds its .gc.
	CityRoot() (string, error)
	// ShowFormula runs one `gc formula show <name>`.
	ShowFormula(name string) Result
	// FormulaSteps reads the formula the city resolves by name, for rig when it
	// names one and for the city itself when it names none, and returns the
	// metadata table each of its steps declares, the table a pour copies onto
	// the step's bead. A formula the city does not resolve, or an answer that
	// does not read, is an error.
	FormulaSteps(rig, name string) ([]map[string]string, error)
	// Agents reads the city's roster. A read that does not answer is an error.
	Agents() ([]Agent, error)
	// NamedSessions reads the named sessions the city's config lists. A read
	// that does not answer is an error.
	NamedSessions() ([]NamedSession, error)
	// Rigs reads the rigs the city names, its HQ among them. A read that does
	// not answer is an error.
	Rigs() ([]Rig, error)
	// CurrentClaim runs one `gc hook current --id-only`: the bead the calling
	// session claimed last. It is empty when gc names none, as for a call from
	// no session or from one that has claimed nothing. Any other answer that
	// names no bead, such as a session gc cannot load, is an error, since the
	// claim could not be read.
	CurrentClaim() (string, error)
	// Within returns the runtime with every command it runs stopped once ctx
	// ends, for an act a caller bounds.
	Within(ctx context.Context) Runtime
	// ClaudeSettings is the settings file Gas City starts each Claude session
	// with, whether or not it is there.
	ClaudeSettings() (string, error)
}

// Sling is one `gc sling <target> <bead> --on <formula> --title <title>`,
// with no <target> when Target is empty, which pours the formula on the bead
// and leaves each step to the route the formula gives it, gc's --rig when Rig
// names one, no --title when Title is empty, and a
// --var for each of Vars, each a <key>=<value> the formula's pour takes. With
// no Formula it is a plain `gc sling <target> <bead>`, which pours the target's
// default_sling_formula. A sling with NoFormula set pours nothing and files no
// convoy (`gc sling <target> <bead> --no-formula --no-convoy`): it routes the
// bead to the target's own name, which a named session's hook serves. Merge,
// when set, is the merge strategy the sling stamps on the bead (--merge), which
// otherwise takes the rig's default.
type Sling struct {
	Rig, Target, Bead, Formula, Title string
	Merge                             string
	Vars                              []string
	NoFormula                         bool
}

// Result is what a command answered: its exit code and its output, standard
// output and standard error together. Code is -1 when it did not run, and Err
// then says why.
type Result struct {
	Code   int
	Output string
	Err    error
}

// Cook is one `gc formula cook <formula> --attach <bead> --var <k>=<v>...`: the
// formula poured as a sub-workflow of its own, which the bead gains a blocks
// edge onto, with each var passed as cook passes only its --var flags.
type Cook struct {
	Formula, Bead string
	Vars          map[string]string
}

// CookResult is a cook's Result, with the root of the workflow it attached,
// read from its --json line, "" when the cook did not answer with one.
type CookResult struct {
	Result
	Root string
}

// SlingResult is a sling's Result. Live is the workflows gc sling named when it
// refused the pour because a live workflow already works the bead, which it
// answers with exit 3 alone (sourceworkflow.ConflictError, read in
// cmd/gc/cmd_sling.go at gastownhall/gascity 8d2fb3120c).
type SlingResult struct {
	Result
	Live []string
}

// City is the Gas City gctk runs in, reached through `gc` on PATH and the
// pack's scripts directory GCTK_SCRIPTS_DIR names. Every command it runs starts
// in dir, the process's own working directory when dir is empty, acts as actor
// when one is named, takes env beside the process's own environment, and stops
// once ctx ends, when ctx is set.
type City struct {
	bin        string
	scriptsDir string
	dir        string
	actor      string
	env        []string
	ctx        context.Context

	once   sync.Once
	agents []agent
	cfgErr error

	modelsMu sync.Mutex
	models   map[string]string

	namedOnce sync.Once
	named     []NamedSession
	namedErr  error

	rigsOnce sync.Once
	rigs     []Rig
	rigsErr  error
}

var _ Runtime = (*City)(nil)

// New returns the city gctk runs in.
func New() *City {
	return &City{bin: "gc", scriptsDir: os.Getenv("GCTK_SCRIPTS_DIR")}
}

// In returns the city with every command it runs starting in dir, for a
// command that reads its checkout or its store from its working directory, as
// seed-audit-reaudit.sh reads the default branch from origin/HEAD there, and gc
// bd resolves the store there when GC_RIG names no rig. An empty dir is the
// process's own. A relative scripts directory is taken from the process's
// working directory first, since a command path that is relative is read from
// dir.
func (c *City) In(dir string) *City {
	scripts := c.scriptsDir
	if abs, err := filepath.Abs(scripts); scripts != "" && err == nil {
		scripts = abs
	}
	return &City{bin: c.bin, scriptsDir: scripts, dir: dir, actor: c.actor, env: c.env, ctx: c.ctx}
}

// As returns the city with every command it runs acting as actor, which
// BEADS_ACTOR names to it, as bead-rehome.sh reads its actor, which a bead
// assigned to someone must be for the script to close it.
func (c *City) As(actor string) *City {
	return &City{bin: c.bin, scriptsDir: c.scriptsDir, dir: c.dir, actor: actor, env: c.env, ctx: c.ctx}
}

// With returns the city with every command it runs taking each of env, a
// <name>=<value>, in place of the process's own value of that name, as Accept
// bounds how long the disposition writer waits for the store's record lock.
func (c *City) With(env ...string) *City {
	return &City{bin: c.bin, scriptsDir: c.scriptsDir, dir: c.dir, actor: c.actor, env: append(slices.Clone(c.env), env...), ctx: c.ctx}
}

// environ is the environment every command the city runs takes: the process's
// own with env and the actor over it, or nil, the process's own, when the city
// names neither.
func (c *City) environ() []string {
	if c.actor == "" && len(c.env) == 0 {
		return nil
	}
	env := append(os.Environ(), c.env...)
	if c.actor != "" {
		env = append(env, "BEADS_ACTOR="+c.actor)
	}
	return env
}

// Within returns the city with every command it runs stopped once ctx ends:
// the command is killed, a child of it that still holds its output keeps the
// call waiting stopGrace longer at most, and the result's Err wraps the error
// that ended ctx. A child of the command stays in gctk's process group, so
// whatever stops that group, such as an order's timeout, still reaches it.
func (c *City) Within(ctx context.Context) Runtime {
	return &City{bin: c.bin, scriptsDir: c.scriptsDir, dir: c.dir, actor: c.actor, env: c.env, ctx: ctx}
}

// Sling runs the sling in gctk's own process group, so whatever stops gctk's
// group, such as an order's timeout, stops the sling with it. Its standard
// input reads nothing.
func (c *City) Sling(s Sling) SlingResult {
	args := []string{"sling"}
	if s.Rig != "" {
		args = append(args, "--rig", s.Rig)
	}
	if s.Target != "" {
		args = append(args, s.Target)
	}
	args = append(args, s.Bead)
	if s.NoFormula {
		args = append(args, "--no-formula", "--no-convoy")
	} else {
		if s.Formula != "" {
			args = append(args, "--on", s.Formula)
		}
		if s.Title != "" {
			args = append(args, "--title", s.Title)
		}
		for _, v := range s.Vars {
			args = append(args, "--var", v)
		}
	}
	if s.Merge != "" {
		args = append(args, "--merge", s.Merge)
	}
	r := c.run(c.bin, args...)
	out := SlingResult{Result: r}
	if r.Code == 3 {
		out.Live = liveWorkflows(r.Output, s.Bead)
	}
	return out
}

// Cook runs the cook in gctk's own process group, its vars in their names'
// order, and reads the root from the JSON line it prints, the summary whose
// root_id names the workflow it attached (formulaCookJSONResult in
// cmd/gc/cmd_formula.go at gastownhall/gascity 03f6fe825c). Its standard input
// reads nothing.
func (c *City) Cook(k Cook) CookResult {
	args := []string{"formula", "cook", k.Formula, "--attach", k.Bead, "--json"}
	for _, name := range slices.Sorted(maps.Keys(k.Vars)) {
		args = append(args, "--var", name+"="+k.Vars[name])
	}
	r := c.run(c.bin, args...)
	out := CookResult{Result: r}
	if r.Code == 0 {
		out.Root = cookedRoot(r.Output)
	}
	return out
}

// FormulaSling is what one formula sling answered: the command's own answer,
// and the root of the run it poured, read from its JSON line, "" when the sling
// did not answer with one.
type FormulaSling struct {
	Bounded
	Root string
}

// SlingFormula runs one `gc sling <target> <formula> --formula --json` under
// ctx, as runBounded runs a command: the formula poured as a run of its own,
// with no bead, and its root routed to target. The root is the workflow_id of
// the JSON line it prints, else its molecule_id (slingJSONResult in
// cmd/gc/cmd_sling.go at gastownhall/gascity dc87c978a3).
func (c *City) SlingFormula(ctx context.Context, target, formula string) FormulaSling {
	b := c.runBounded(ctx, c.bin, "sling", target, formula, "--formula", "--json")
	out := FormulaSling{Bounded: b}
	if b.Code != 0 || b.Err != nil {
		return out
	}
	sc := bufio.NewScanner(strings.NewReader(b.Stdout))
	for sc.Scan() {
		var line struct {
			WorkflowID string `json:"workflow_id"`
			MoleculeID string `json:"molecule_id"`
		}
		if json.Unmarshal([]byte(strings.TrimSpace(sc.Text())), &line) == nil {
			if root := cmp.Or(line.WorkflowID, line.MoleculeID); root != "" {
				out.Root = root
			}
		}
	}
	return out
}

// cookedRoot is the root_id of the last JSON line in output that names one,
// "" when none does.
func cookedRoot(output string) string {
	root := ""
	sc := bufio.NewScanner(strings.NewReader(output))
	for sc.Scan() {
		var line struct {
			RootID string `json:"root_id"`
		}
		if json.Unmarshal([]byte(strings.TrimSpace(sc.Text())), &line) == nil && line.RootID != "" {
			root = line.RootID
		}
	}
	return root
}

// conflictLine opens the line gc sling prints for each source bead whose live
// workflows refuse a pour (printSourceWorkflowConflictLines in
// cmd/gc/cmd_sling.go): "gc sling: source bead <bead> already has live
// workflow(s): <id>,<id>".
const conflictLine = "gc sling: source bead "

// liveWorkflows is the workflows output names as live on bead, each once.
func liveWorkflows(output, bead string) []string {
	var out []string
	sc := bufio.NewScanner(strings.NewReader(output))
	for sc.Scan() {
		rest, ok := strings.CutPrefix(strings.TrimSpace(sc.Text()), conflictLine)
		if !ok {
			continue
		}
		named, ids, ok := strings.Cut(rest, " already has live workflow(s): ")
		if !ok || named != bead {
			continue
		}
		for _, id := range strings.Split(ids, ",") {
			if id = strings.TrimSpace(id); id != "" && !slices.Contains(out, id) {
				out = append(out, id)
			}
		}
	}
	return out
}

// agent is one agent the city's config names: the rig directory it serves, its
// name, and, when Own is set, the default sling formula it names itself, which
// may be empty.
type agent struct {
	Dir, Name, Formula string
	Own                bool
	// Provider is the provider the agent runs on, and Model the model its own
	// option defaults name, "" when they name none.
	Provider, Model string
}

// DefaultFormula reads `gc config show --json` once per process. An agent
// answers to s.Target when its directory is the part of s.Target before its
// last slash, none when s.Target has none, and its name is the rest, or the
// rest's last dot-separated part, since a pack's agent is addressed by its
// binding and its name (ParseQualifiedName and BindingQualifiedName in
// internal/config/config.go at gastownhall/gascity 8d2fb3120c), and the
// config's JSON carries no binding. Two agents that answer with different
// formulas of their own are no answer. The JSON carries only an agent's own
// default: the one its pack's [agent_defaults] gives it, which gc sling pours
// when the agent names none, is a runtime-only field it leaves out
// (InheritedDefaultSlingFormula and EffectiveDefaultSlingFormula in
// internal/config/config.go at 8d2fb3120c). So when an agent that answers names
// none of its own, Gas City's dry run of the sling says which it pours.
func (c *City) DefaultFormula(s Sling) (string, error) {
	c.once.Do(func() { c.agents, c.cfgErr = c.readAgents() })
	if c.cfgErr != nil {
		return "", c.cfgErr
	}
	dir, name := "", s.Target
	if i := strings.LastIndex(s.Target, "/"); i >= 0 {
		dir, name = s.Target[:i], s.Target[i+1:]
	}
	var formulas []string
	matched, inherits := false, false
	for _, a := range c.agents {
		if a.Dir != dir || (a.Name != name && !strings.HasSuffix(name, "."+a.Name)) {
			continue
		}
		matched = true
		if !a.Own {
			inherits = true
		} else if !slices.Contains(formulas, a.Formula) {
			formulas = append(formulas, a.Formula)
		}
	}
	switch {
	case !matched:
		return "", fmt.Errorf("no agent in the city's config answers to %s", s.Target)
	case inherits:
		return c.dryRunFormula(s)
	case len(formulas) > 1:
		return "", fmt.Errorf("the agents in the city's config that answer to %s name different default formulas (%s)", s.Target, strings.Join(formulas, ", "))
	}
	return formulas[0], nil
}

// dryRunFormula is the default formula `gc sling --dry-run` says sling s pours.
// Its preview prints the formula EffectiveDefaultSlingFormula resolves, and its
// --json form prints none (dryRunSingle and dryRunBatch in cmd/gc/cmd_sling.go
// at gastownhall/gascity 8d2fb3120c). Without --force the preview stops at a
// bead a live workflow already works, before it prints the formula
// (dryRunReportBlockingWorkflow there). A dry run executes nothing.
func (c *City) dryRunFormula(s Sling) (string, error) {
	if s.Bead == "" {
		return "", fmt.Errorf("%s names no default formula of its own, and with no bead to name, gc sling --dry-run cannot say which its pack gives it", s.Target)
	}
	args := []string{"sling"}
	if s.Rig != "" {
		args = append(args, "--rig", s.Rig)
	}
	args = append(args, s.Target, s.Bead, "--dry-run", "--force")
	r := c.run(c.bin, args...)
	if r.Code != 0 {
		return "", fmt.Errorf("%s names no default formula of its own, and gc sling --dry-run did not say which its pack gives it: %s", s.Target, r.why())
	}
	f, ok := dryRunDefault(r.Output)
	if !ok {
		return "", fmt.Errorf("%s names no default formula of its own, and gc sling --dry-run's preview did not read: %s", s.Target, r.Tail())
	}
	return f, nil
}

// The lines of a dry run's preview that dryRunDefault reads: the heading over
// the default formula, for a bead or for each open child of a container, the
// formula's line under it, and the preview's last line.
const (
	defaultHeading      = "Default formula:"
	defaultChildHeading = "Default formula (per open child):"
	formulaLine         = "  Formula: "
	previewEnd          = "No side effects executed (--dry-run)."
)

// dryRunDefault reads the formula a dry run's preview pours by default: the
// formula line under its default formula heading, or empty when a preview that
// reached its last line has no such heading. ok is false for a preview that
// stops short of its last line, a heading with no formula line under it, or two
// headings.
func dryRunDefault(preview string) (formula string, ok bool) {
	lines := strings.Split(strings.ReplaceAll(preview, "\r\n", "\n"), "\n")
	ended := false
	for i, l := range lines {
		switch l {
		case previewEnd:
			ended = true
		case defaultHeading, defaultChildHeading:
			if formula != "" || i+1 == len(lines) {
				return "", false
			}
			f, found := strings.CutPrefix(lines[i+1], formulaLine)
			if f = strings.TrimSpace(f); !found || f == "" {
				return "", false
			}
			formula = f
		}
	}
	if !ended {
		return "", false
	}
	return formula, true
}

func (c *City) readAgents() ([]agent, error) {
	r := c.run(c.bin, "config", "show", "--json")
	if r.Code != 0 {
		return nil, fmt.Errorf("gc config show did not read the city's config: %s", r.why())
	}
	var shown struct {
		Config struct {
			Agents []struct {
				Name                string  `json:"Name"`
				Dir                 string  `json:"Dir"`
				DefaultSlingFormula *string `json:"DefaultSlingFormula"`
				Provider            string  `json:"Provider"`
				OptionDefaults      struct {
					Model string `json:"model"`
				} `json:"OptionDefaults"`
			} `json:"Agents"`
		} `json:"config"`
	}
	if err := json.Unmarshal([]byte(r.Output), &shown); err != nil {
		return nil, fmt.Errorf("gc config show's answer did not decode: %v", err)
	}
	out := make([]agent, 0, len(shown.Config.Agents))
	for _, a := range shown.Config.Agents {
		ag := agent{Dir: a.Dir, Name: a.Name, Provider: a.Provider, Model: a.OptionDefaults.Model}
		if a.DefaultSlingFormula != nil {
			ag.Formula, ag.Own = strings.TrimSpace(*a.DefaultSlingFormula), true
		}
		out = append(out, ag)
	}
	return out, nil
}

// ClassModel is the model Gas City resolves for the agents named name, the
// class a lesson scenario runs on: the model an agent's own option defaults
// name, else the one its provider's resolved option defaults name, which `gc
// config explain --provider <provider> --json` prints. A scenario's run
// starts the class's provider by the agents of the name, so every agent of it
// must resolve one model. It reads gc config show once per process, as
// DefaultFormula does, and each provider once.
func (c *City) ClassModel(name string) (string, error) {
	c.once.Do(func() { c.agents, c.cfgErr = c.readAgents() })
	if c.cfgErr != nil {
		return "", c.cfgErr
	}
	var models []string
	for _, a := range c.agents {
		if a.Name != name {
			continue
		}
		m := a.Model
		if m == "" {
			var err error
			if m, err = c.providerModel(a.Provider); err != nil {
				return "", err
			}
		}
		if m == "" {
			return "", fmt.Errorf("an agent %s resolves no model: neither its option defaults nor its provider %s name one", name, a.Provider)
		}
		if !slices.Contains(models, m) {
			models = append(models, m)
		}
	}
	switch len(models) {
	case 0:
		return "", fmt.Errorf("the city's config names no agent %s", name)
	case 1:
		return models[0], nil
	}
	return "", fmt.Errorf("the agents named %s resolve to models %s, not one", name, strings.Join(models, ", "))
}

// providerModel is the model the provider's resolved option defaults name.
func (c *City) providerModel(provider string) (string, error) {
	c.modelsMu.Lock()
	defer c.modelsMu.Unlock()
	if m, ok := c.models[provider]; ok {
		return m, nil
	}
	if provider == "" {
		return "", errors.New("an agent names no provider")
	}
	r := c.run(c.bin, "config", "explain", "--provider", provider, "--json")
	if r.Code != 0 {
		return "", fmt.Errorf("gc config explain did not resolve the provider %s: %s", provider, r.why())
	}
	var spec struct {
		Resolved struct {
			OptionDefaults struct {
				Model string `json:"model"`
			} `json:"option_defaults"`
		} `json:"resolved"`
	}
	if err := json.Unmarshal([]byte(r.Output), &spec); err != nil {
		return "", fmt.Errorf("gc config explain's answer for %s did not decode: %v", provider, err)
	}
	if c.models == nil {
		c.models = map[string]string{}
	}
	c.models[provider] = spec.Resolved.OptionDefaults.Model
	return c.models[provider], nil
}

// Wake runs the wake in gctk's own process group, and Gas City's reconciler
// starts the session on its next tick when it has a reason to run, such as a
// configured agent (gc session wake in docs/reference/cli.md, at
// gastownhall/gascity 192fa2d394). Its standard input reads nothing.
func (c *City) Wake(session string) Result {
	return c.run(c.bin, "session", "wake", session)
}

// CurrentClaim reads the claim gc stamps on the session GC_SESSION_ID names
// (cmd/gc/cmd_hook_current.go, at gastownhall/gascity fcd6c055e8f4). gc exits 1
// for a call with no session and for a session that has claimed nothing, and
// also when it cannot open the session store or load the session's bead, so
// only its words tell a call it names no claim for from a read that failed
// (namesNoClaim). Its standard input reads nothing.
func (c *City) CurrentClaim() (string, error) {
	r := c.run(c.bin, "hook", "current", "--id-only")
	if f := strings.Fields(r.Output); r.Code == 0 && len(f) > 0 {
		return f[len(f)-1], nil
	}
	if r.Code == 1 && namesNoClaim(r.Tail()) {
		return "", nil
	}
	return "", fmt.Errorf("gc hook current did not read the claim (%s)", r.why())
}

// namesNoClaim is whether line is gc hook current's answer for a call with no
// session identity or for a session that has claimed nothing, in the words
// cmdHookCurrent and doHookCurrent print (cmd/gc/cmd_hook_current.go, at
// gastownhall/gascity fcd6c055e8f4).
func namesNoClaim(line string) bool {
	rest, ok := strings.CutPrefix(line, "gc hook current: ")
	return ok && (strings.HasPrefix(rest, "no session identity") || strings.Contains(rest, " has no current claim"))
}

// Nudge runs the nudge in gctk's own process group, with gc's default
// delivery, wait-idle: the message arrives as a prompt at the session's next
// idle boundary, and a session that is asleep, or not yet at a boundary, gets
// it queued (gc session nudge in docs/reference/cli.md, and gc nudge in
// cmd/gc/cmd_nudge.go, at gastownhall/gascity 192fa2d394). Its standard input
// reads nothing.
func (c *City) Nudge(session, message string) Result {
	return c.run(c.bin, "session", "nudge", session, message)
}

// NudgeNow runs the nudge with immediate delivery: the message reaches a
// running turn where the session's runtime can steer, and the next idle
// boundary otherwise (--delivery, gc session nudge in docs/reference/cli.md, at
// gastownhall/gascity bfe7a19cc2). Given a bead, it also passes
// --reference-bead, which the city's build carries from its fork
// (zookanalytics/gascity 51055e7d3f), so a nudge about the same bead still
// queued for the session is replaced rather than stacked. Gas City as shipped
// has no such flag, so a caller that must run on it passes no bead. Its
// standard input reads nothing.
func (c *City) NudgeNow(session, message, bead string) Result {
	args := []string{"session", "nudge", "--delivery", "immediate"}
	if bead != "" {
		args = append(args, "--reference-bead", bead)
	}
	return c.run(c.bin, append(args, session, message)...)
}

// Script runs the script from the directory GCTK_SCRIPTS_DIR names, which the
// pack's caller of gctk sets, as gctk-resolve.sh does for a bridge.
func (c *City) Script(name string, args ...string) Result {
	if c.scriptsDir == "" {
		return Result{Code: -1, Err: errors.New("GCTK_SCRIPTS_DIR names no pack scripts directory, so " + name + " cannot be run")}
	}
	return c.run(filepath.Join(c.scriptsDir, name), args...)
}

// CityRoot is GC_CITY_PATH, GC_CITY or GC_CITY_ROOT, the first that names an
// absolute directory holding .gc, else the path `gc rig list --json` gives the
// city's HQ rig, the chain Accept's lock reads (city_root in
// assets/scripts/gc-helm.sh).
func (c *City) CityRoot() (string, error) {
	for _, v := range []string{"GC_CITY_PATH", "GC_CITY", "GC_CITY_ROOT"} {
		if p := os.Getenv(v); filepath.IsAbs(p) && isDir(filepath.Join(p, ".gc")) {
			return p, nil
		}
	}
	r := c.run(c.bin, "rig", "list", "--json")
	if r.Code != 0 {
		return "", fmt.Errorf("no city root: GC_CITY_PATH, GC_CITY and GC_CITY_ROOT name none, and gc rig list did not read: %s", r.why())
	}
	var list struct {
		Rigs []struct {
			Path string `json:"path"`
			HQ   bool   `json:"hq"`
		} `json:"rigs"`
	}
	if err := json.Unmarshal([]byte(r.Output), &list); err != nil {
		return "", fmt.Errorf("no city root: gc rig list's answer did not decode: %v", err)
	}
	for _, rig := range list.Rigs {
		if rig.HQ && rig.Path != "" && isDir(filepath.Join(rig.Path, ".gc")) {
			return rig.Path, nil
		}
	}
	return "", errors.New("no city root: GC_CITY_PATH, GC_CITY and GC_CITY_ROOT name none, and gc rig list names no HQ rig holding .gc")
}

// ValidateConfig runs one `gc config show --validate --city <city>`, which
// loads the config of the city directory city names as the controller would
// and exits non-zero when it does not load. It is a method of City alone,
// outside Runtime, for the one domain that checks a city's config before the
// city's own root takes it.
func (c *City) ValidateConfig(city string) Result {
	return c.run(c.bin, "config", "show", "--validate", "--city", city)
}

// ClaudeSettings is <city root>/.gc/settings.json, which Gas City projects
// before each Claude start and passes with --settings (ensureClaudeSettingsArgs
// and settingsArgs in cmd/gc/cmd_start.go at gastownhall/gascity 5f7cd988a6).
func (c *City) ClaudeSettings() (string, error) {
	root, err := c.CityRoot()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, ".gc", "settings.json"), nil
}

// CityName is the city's name as Gas City's SessionStart hook prints it in a
// session's beacon: the name the city's .gc/site.toml binds, else the one its
// config declares, else its root's base name (applyWorkspaceIdentityBinding in
// internal/config/site_binding.go and loadedCityName in
// cmd/gc/effective_identity.go at gastownhall/gascity 12c515e49a). `gc config
// show --json` prints the declared name, and the resolved one where the config
// declares none, but never the bound one in place of a declared one
// (configForDisplay in cmd/gc/cmd_config.go), so the binding is read first. The
// config's read is bounded by RosterWait.
func (c *City) CityName() (string, error) {
	root, err := c.CityRoot()
	if err != nil {
		return "", err
	}
	if name, err := siteName(root); err != nil || name != "" {
		return name, err
	}
	shown, err := c.showConfig(root)
	if err != nil {
		return "", err
	}
	return shown.cityName()
}

// SessionSocket is the socket of the tmux server Gas City runs the city's
// sessions on: the config's [session] socket, else the city's name as CityName
// reads it (tmuxConfigFromSession in cmd/gc/providers.go and loadedCityName in
// cmd/gc/effective_identity.go at gastownhall/gascity a389789c52). It reads the
// config once, bounded by RosterWait.
func (c *City) SessionSocket() (string, error) {
	root, err := c.CityRoot()
	if err != nil {
		return "", err
	}
	shown, err := c.showConfig(root)
	if err != nil {
		return "", err
	}
	if socket := strings.TrimSpace(shown.Config.Session.Socket); socket != "" {
		return socket, nil
	}
	if name, err := siteName(root); err != nil || name != "" {
		return name, err
	}
	return shown.cityName()
}

// siteName is the name the city's .gc/site.toml binds, "" when it binds none.
func siteName(root string) (string, error) {
	raw, err := os.ReadFile(filepath.Join(root, ".gc", "site.toml"))
	switch {
	case errors.Is(err, os.ErrNotExist):
		return "", nil
	case err != nil:
		return "", fmt.Errorf("the city's site binding did not read: %v", err)
	}
	var site struct {
		Name string `toml:"workspace_name"`
	}
	if err := toml.Unmarshal(raw, &site); err != nil {
		return "", fmt.Errorf("the city's site binding did not decode: %v", err)
	}
	return strings.TrimSpace(site.Name), nil
}

// shownConfig is the part of `gc config show --json` the city's name and its
// session socket are read from.
type shownConfig struct {
	Config *struct {
		Workspace struct {
			Name string `json:"Name"`
		} `json:"Workspace"`
		Session struct {
			Socket string `json:"Socket"`
		} `json:"Session"`
	} `json:"config"`
}

// showConfig reads the config of the city at root, bounded by RosterWait.
func (c *City) showConfig(root string) (shownConfig, error) {
	var shown shownConfig
	out, err := c.readBounded(RosterWait, c.bin, "config", "show", "--json", "--city", root)
	if err != nil {
		return shown, fmt.Errorf("gc config show did not read the city's config: %v", err)
	}
	if err := json.Unmarshal(out, &shown); err != nil {
		return shown, fmt.Errorf("gc config show's answer did not decode: %v", err)
	}
	if shown.Config == nil {
		return shown, errors.New("gc config show named no city")
	}
	return shown, nil
}

// cityName is the name the config declares, or resolves where it declares none.
func (s shownConfig) cityName() (string, error) {
	if s.Config == nil || strings.TrimSpace(s.Config.Workspace.Name) == "" {
		return "", errors.New("gc config show named no city")
	}
	return strings.TrimSpace(s.Config.Workspace.Name), nil
}

func isDir(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}

// stopGrace bounds how long a command that was stopped, or a child of it that
// holds its output, keeps the call waiting after the kill.
const stopGrace = 2 * time.Second

// run runs bin with args in the city's directory, the process's own working
// directory when it names none, as the city's actor when it names one, its
// standard input reading nothing, and returns its exit code and its output.
// With the city's ctx set it stops the command once ctx ends.
func (c *City) run(bin string, args ...string) Result {
	cmd := exec.Command(bin, args...)
	if c.ctx != nil {
		cmd = exec.CommandContext(c.ctx, bin, args...)
		cmd.WaitDelay = stopGrace
	}
	cmd.Dir = c.dir
	cmd.Env = c.environ()
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	err := cmd.Run()
	var ee *exec.ExitError
	switch {
	case err != nil && c.ctx != nil && c.ctx.Err() != nil:
		return Result{Code: -1, Output: out.String(), Err: fmt.Errorf("%s was stopped: %w", filepath.Base(bin), c.ctx.Err())}
	case err == nil:
		return Result{Code: 0, Output: out.String()}
	case errors.As(err, &ee):
		return Result{Code: ee.ExitCode(), Output: out.String()}
	default:
		return Result{Code: -1, Output: out.String(), Err: err}
	}
}

// why is a result's failure in one line: why it did not run, or its exit and
// its output's last line.
func (r Result) why() string {
	if r.Err != nil {
		return r.Err.Error()
	}
	return fmt.Sprintf("exit %d: %s", r.Code, r.Tail())
}

// Tail is the last line of the output that is not blank, "it printed nothing"
// when none is.
func (r Result) Tail() string {
	lines := strings.Split(strings.TrimSpace(r.Output), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if l := strings.TrimSpace(lines[i]); l != "" {
			return l
		}
	}
	return "it printed nothing"
}

// Failure is why a result is a failure, in one line, empty for exit 0.
func (r Result) Failure() string {
	if r.Err == nil && r.Code == 0 {
		return ""
	}
	return r.why()
}
