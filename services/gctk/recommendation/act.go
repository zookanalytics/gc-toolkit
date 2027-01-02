package recommendation

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

// A recommendation names the act the operator's yes makes, and each act is
// one definition here: the keys it takes and the flag an asker records each
// with, when an asker records it, what refuses it when recorded, when Accept
// takes it, what a yes to it does, the one call that makes it, and how an
// acceptance of it that an earlier Accept left is finished. Record and Accept
// look an act up by the name its record carries and run it through its
// definition. Every other part asks the offer what a yes does (Offer.AfterYes)
// and whether it carries the bead on (Offer.CarriesOn), and reads no act's
// name or keys.

// Act is the act a recommendation's yes makes, as its record names it: the
// name of one definition, and the keys that definition takes. It holds the
// keys of every definition, and an act carries only its own definition's.
type Act struct {
	Name string `json:"name"`
	// Formula and Vars are the start's keys: the formula a yes starts on the
	// bead, and each var of it the recommender chose, as <key>=<value>.
	Formula string   `json:"formula,omitempty"`
	Vars    []string `json:"vars,omitempty"`
	// Kind, Successor and Digest are the close's keys: the kind of close the
	// disposition writer makes, the bead the close names, and the digest of the
	// bead as it stood when the close was recorded.
	Kind      string `json:"kind,omitempty"`
	Successor string `json:"successor,omitempty"`
	Digest    string `json:"digest,omitempty"`
}

// Answer is the act of a yes that answers the question and does nothing more.
func Answer() Act { return Act{Name: "answer"} }

// Start is the act of a yes that starts the formula on the bead, with each
// var of it the recommender chose, as <key>=<value>.
func Start(formula string, vars ...string) Act {
	return Act{Name: "start", Formula: formula, Vars: vars}
}

// Close is the act of a yes that answers the question and closes the bead as
// kind, naming successor, which under not-needed may be empty for the question.
func Close(kind, successor string) Act {
	return Act{Name: "close", Kind: kind, Successor: successor}
}

// key is one key an act takes beside its name: its name in the record, and the
// flag an asker records it with, its argument and what it gives. A key that
// takes many values takes the flag once for each. A key with no flag is one the
// command computes, which a record needs when it is required.
type key struct {
	name, flag, arg, usage string
	many, required         bool
	// has reports whether the act carries the key, and set gives the act the
	// values its flag was given, in order.
	has func(a Act) bool
	set func(a *Act, vals []string)
}

var (
	formulaKey = key{name: "formula", flag: "formula", arg: "<name>", required: true,
		usage: "the formula a yes starts on the bead",
		has:   func(a Act) bool { return strings.TrimSpace(a.Formula) != "" },
		set:   func(a *Act, vals []string) { a.Formula = strings.TrimSpace(vals[len(vals)-1]) }}
	varsKey = key{name: "vars", flag: "var", arg: "<key>=<value>", many: true,
		usage: "a var of the formula the recommender chose, <key>=<value>",
		has:   func(a Act) bool { return len(a.Vars) > 0 },
		set:   func(a *Act, vals []string) { a.Vars = slices.Clone(vals) }}
)

// definition is one act, whole. Its methods are the act's answers to what
// every part asks of a recommendation.
type definition interface {
	// keys are the keys the act takes beside its name.
	keys() []key
	// when says when an asker records the act, and yes what a yes to it does,
	// as gctk bead recommend --help gives them.
	when() string
	yes() string
	// carriesOn reports whether a yes makes the bead's next step itself, so
	// the bead needs no arm of its own, and nothing but its question may hold
	// it at the yes. An act that does not leaves the next step to the bead's
	// own wait.
	carriesOn() bool
	// readsWaiters reports whether the offer of a reads the open beads that
	// wait on the bead, as a close as not needed does, which frees them.
	readsWaiters(a Act) bool
	// validate refuses, with exit 2 and before anything is read, keys the act
	// cannot take as given.
	validate(a Act) error
	// check refuses rec's act when recorded on the bead row, beyond the checks
	// of the question every act shares, and returns the act as the record
	// holds it, with each key the command computes.
	check(r *Recommendations, row *ledger.Record, rec Recommendation) (Act, error)
	// takes decides whether Accept takes the recommendation now, once the
	// checks of its question that every act shares have passed, and says why
	// not in o.Refused.
	takes(s *Snapshot, o *Offer, row *ledger.Record, rec *Recommendation, by asked) error
	// atYes refuses the recommendation at the yes by the checks that read past
	// the store, which Accept's live read and its dry run run once the offer
	// takes it, and the board's offer does not.
	atYes(r *Recommendations, row *ledger.Record, rec Recommendation) error
	// afterYes says what a yes to the act does on the bead row.
	afterYes(row *ledger.Record, a Act) string
	// accepted is the act as Accept makes it on the bead, with the vars its
	// caller settled.
	accepted(bead string, a Act, given []string) (Act, error)
	// make makes the act once Accept's answer stands, and finish finishes an
	// acceptance of it that an earlier Accept left.
	make(r *Recommendations, t *taking) error
	finish(r *Recommendations, t *taking) error
}

// acts are the definitions, in the order gctk bead recommend --help gives them.
var acts = []struct {
	name string
	def  definition
}{
	{"answer", answerAct{}},
	{"start", startAct{}},
	{"close", closeAct{}},
}

// definitionOf is the definition of the act name names.
func definitionOf(name string) (definition, bool) {
	for _, a := range acts {
		if a.name == name {
			return a.def, true
		}
	}
	return nil, false
}

// ActNames are the names of the acts.
func ActNames() []string {
	out := make([]string, 0, len(acts))
	for _, a := range acts {
		out = append(out, a.name)
	}
	return out
}

// ActHelp is one act as gctk bead recommend --help gives it: its name, the
// flags an asker records its keys with, when to record it, and what a yes to
// it does.
type ActHelp struct {
	Name      string
	Flags     []string
	When, Yes string
}

// Acts are the acts, as their definitions give them, in order.
func Acts() []ActHelp {
	out := make([]ActHelp, 0, len(acts))
	for _, a := range acts {
		h := ActHelp{Name: a.name, When: a.def.when(), Yes: a.def.yes()}
		for _, k := range a.def.keys() {
			if k.flag == "" {
				continue
			}
			f := "--" + k.flag + " " + k.arg
			switch {
			case k.required:
				f += ", required"
			case k.many:
				f += ", repeatable"
			}
			h.Flags = append(h.Flags, f)
		}
		out = append(out, h)
	}
	return out
}

// ActFlag is a flag an asker records an act's key with: its name, its
// argument, what it gives, and whether it is given once for each value.
type ActFlag struct {
	Name, Arg, Usage string
	Many             bool
}

// ActFlags are the flags of every act's keys, each once, in the acts' order.
func ActFlags() []ActFlag {
	var out []ActFlag
	for _, a := range acts {
		for _, k := range a.def.keys() {
			if k.flag == "" || slices.ContainsFunc(out, func(f ActFlag) bool { return f.Name == k.flag }) {
				continue
			}
			out = append(out, ActFlag{Name: k.flag, Arg: k.arg, Usage: k.usage + ", for --act " + a.name, Many: k.many})
		}
	}
	return out
}

// ActFrom is the act name names, with the keys the flags it was given set, by
// the flag's name. It refuses, with exit 2 and before anything is read, no
// name, a name no definition holds, a flag the act does not take, a key it
// requires that no flag gives, and keys it cannot take as given.
func ActFrom(name string, given map[string][]string) (Act, error) {
	name = strings.TrimSpace(name)
	def, ok := definitionOf(name)
	switch {
	case name == "":
		return Act{}, stop(2, "--act names the act the operator's yes makes, and it is empty: one of %s, which gctk bead recommend --help gives", strings.Join(ActNames(), ", "))
	case !ok:
		return Act{}, stop(2, "--act %s is none of the acts: %s, which gctk bead recommend --help gives", name, strings.Join(ActNames(), ", "))
	}
	a := Act{Name: name}
	flags := make([]string, 0, len(given))
	for f := range given {
		flags = append(flags, f)
	}
	slices.Sort(flags)
	for _, f := range flags {
		i := slices.IndexFunc(def.keys(), func(k key) bool { return k.flag == f })
		if i < 0 {
			return Act{}, stop(2, "--act %s takes %s, not --%s, which gctk bead recommend --help gives for each act", name, flagsSaid(def), f)
		}
		if vals := given[f]; len(vals) > 0 {
			def.keys()[i].set(&a, vals)
		}
	}
	for _, k := range def.keys() {
		if k.required && k.flag != "" && !k.has(a) {
			return Act{}, stop(2, "--act %s needs --%s %s, %s", name, k.flag, k.arg, k.usage)
		}
	}
	return a, def.validate(a)
}

// flagsSaid is the flags the act takes, for a message.
func flagsSaid(def definition) string {
	var out []string
	for _, k := range def.keys() {
		if k.flag != "" {
			out = append(out, "--"+k.flag)
		}
	}
	if len(out) == 0 {
		return "no flag"
	}
	return strings.Join(out, " and ")
}

// def is the act's definition, and refuses, with exit 2, an act whose name no
// definition holds and keys the act cannot take as given.
func (a Act) def() (definition, error) {
	def, ok := definitionOf(a.Name)
	if !ok {
		return nil, stop(2, "the act %q is none of the acts: %s", a.Name, strings.Join(ActNames(), ", "))
	}
	return def, def.validate(a)
}

// UnmarshalJSON reads an act through its definition, and refuses one that
// names no act, names one no definition holds, carries a key that act does not
// take, or lacks a key it requires.
func (a *Act) UnmarshalJSON(raw []byte) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return err
	}
	var name string
	if v, ok := fields["name"]; ok {
		if err := json.Unmarshal(v, &name); err != nil {
			return fmt.Errorf("its act's name is no string (%v)", err)
		}
	}
	def, ok := definitionOf(name)
	switch {
	case strings.TrimSpace(name) == "":
		return errors.New("its act names no act")
	case !ok:
		return fmt.Errorf("its act %q is none of the acts (%s)", name, strings.Join(ActNames(), ", "))
	}
	names := make([]string, 0, len(fields))
	for f := range fields {
		names = append(names, f)
	}
	slices.Sort(names)
	for _, f := range names {
		if f != "name" && !slices.ContainsFunc(def.keys(), func(k key) bool { return k.name == f }) {
			return fmt.Errorf("the act %s takes no key %q", name, f)
		}
	}
	type plain Act
	var p plain
	if err := json.Unmarshal(raw, &p); err != nil {
		return err
	}
	for _, k := range def.keys() {
		if k.required && !k.has(Act(p)) {
			return fmt.Errorf("the act %s lacks its key %q", name, k.name)
		}
	}
	*a = Act(p)
	return nil
}

// strictFields refuses a JSON object that lacks a field need names, or carries
// one neither need nor may names, and says of what.
func strictFields(raw []byte, what string, need []string, may ...string) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return err
	}
	for _, f := range need {
		if _, ok := fields[f]; !ok {
			return fmt.Errorf("%s names no %s", what, f)
		}
	}
	names := make([]string, 0, len(fields))
	for f := range fields {
		names = append(names, f)
	}
	slices.Sort(names)
	for _, f := range names {
		if !slices.Contains(need, f) && !slices.Contains(may, f) {
			return fmt.Errorf("%s carries %q, which it does not take", what, f)
		}
	}
	return nil
}

// answerAct is a yes that answers the question alone: the work the question
// holds goes on by the wait it already has.
type answerAct struct{}

func (answerAct) keys() []key { return nil }

func (answerAct) when() string {
	return "the question already holds work that goes on once it is answered, such as an arm behind it, a merge it holds or a run parked on it"
}

func (answerAct) yes() string {
	return "answers the question, and the work it holds goes on by the wait it already has"
}

func (answerAct) carriesOn() bool { return false }

func (answerAct) readsWaiters(Act) bool { return false }

func (answerAct) validate(Act) error { return nil }

func (answerAct) check(_ *Recommendations, _ *ledger.Record, rec Recommendation) (Act, error) {
	return rec.Act, nil
}

func (answerAct) takes(_ *Snapshot, o *Offer, _ *ledger.Record, _ *Recommendation, _ asked) error {
	o.Takes = true
	return nil
}

func (answerAct) atYes(*Recommendations, *ledger.Record, Recommendation) error { return nil }

func (answerAct) afterYes(row *ledger.Record, _ Act) string { return letsGoOn(row) }

func (answerAct) accepted(bead string, a Act, given []string) (Act, error) {
	if len(given) > 0 {
		return a, stop(2, "%s's recommendation only answers the question, so a --var has nothing to reach. Nothing started", bead)
	}
	return a, nil
}

func (answerAct) make(r *Recommendations, t *taking) error { return r.clearAfter(t) }

func (answerAct) finish(r *Recommendations, t *taking) error { return r.clearAfter(t) }

// startAct is a yes that answers the question and starts a formula on the
// bead, which carries the work on.
type startAct struct{}

func (startAct) keys() []key { return []key{formulaKey, varsKey} }

func (startAct) when() string {
	return "a formula carries the course on, and nothing behind the question does"
}

func (startAct) yes() string { return "answers the question and starts the formula on the bead" }

func (startAct) carriesOn() bool { return true }

func (startAct) readsWaiters(Act) bool { return false }

func (startAct) validate(a Act) error {
	if strings.TrimSpace(a.Formula) == "" {
		return stop(2, "--act start needs --formula <name>, the formula a yes starts on the bead")
	}
	if err := CheckVars(a.Vars); err != nil {
		return err
	}
	return onceEach(a.Vars)
}

// check refuses a start on a bead no rig holds, a formula the city does not
// resolve, one given without a var it requires, and a start on a bead with a
// route or an arm, whose dispatch the question's answer would free beside
// Accept's own start.
func (startAct) check(r *Recommendations, row *ledger.Record, rec Recommendation) (Act, error) {
	a := rec.Act
	if err := r.checkRig(row.ID, a); err != nil {
		return a, err
	}
	if err := r.checkFormula(a); err != nil {
		return a, err
	}
	if d := DispatchOn(row); d != "" {
		return a, stop(4, "%s is %s, so the question's answer would free it to that dispatch beside Accept's own start of %s. Record --act answer, since that dispatch already carries the work once the operator answers, or remove the dispatch first. Nothing recorded", row.ID, d, a.Formula)
	}
	return a, nil
}

func (startAct) takes(s *Snapshot, o *Offer, row *ledger.Record, rec *Recommendation, by asked) error {
	return s.carryOn(o, row, rec, by.answering, "Accept's own start of "+rec.Act.Formula, rec.Act.Formula+" starts")
}

func (startAct) atYes(*Recommendations, *ledger.Record, Recommendation) error { return nil }

func (startAct) afterYes(row *ledger.Record, a Act) string {
	return "starts " + a.Formula + " on " + row.ID
}

// accepted puts each var its caller settled in the place of the
// recommendation's var of that key.
func (startAct) accepted(_ string, a Act, given []string) (Act, error) {
	a.Vars = merged(a.Vars, given)
	return a, nil
}

// make reads again that nothing but the question it answered holds the bead,
// slings the formula titled with the token, with the acceptance's vars, lifts
// the bead's hold:mayor, since an Accept is a placement, and clears the
// recommendation last. Something holding the bead by then, or a sling that
// landed no pour under the token, reopens the question from Accept's own
// answer.
func (startAct) make(r *Recommendations, t *taking) error {
	formula, bead := t.act.Formula, t.bead
	again, err := r.guardsOf(bead, t.rec)
	switch {
	case err != nil:
		return stop(4, "could not read what holds %s again after its acceptance %s (%v), so nothing is started yet. The next Accept finishes it once the store answers: gctk bead accept %s", bead, t.token, err, t.rec.Question)
	case again.Dispatch != "" || len(again.Holding) > 0:
		why := fmt.Sprintf("%s still waits on %s", bead, strings.Join(again.Holding, " "))
		if again.Dispatch != "" {
			why = fmt.Sprintf("%s is %s now", bead, again.Dispatch)
		}
		back := r.reopen("Accept stood down: "+why, t.rec.Question)
		return stop(4, "%s, so %s does not start ahead of it.%s Discuss it: gc-helm engage %s", why, formula, back, bead)
	}

	// The root the sling pours names the acceptance that sent it, by its
	// title. A graph.v2 formula reads the bead as its input convoy's one
	// tracked member, so the sling carries no var of its own, only each var
	// the acceptance was made with.
	res := r.Runtime.Sling(gascity.Sling{Rig: r.Rig, Bead: bead, Formula: formula, Title: formula + " accept:" + t.token, Vars: t.act.Vars})
	if res.Code != 0 {
		// A sling can fail after its pour committed, and that pour runs, so the
		// token's root decides whether the start landed.
		root, err := r.tokenRoot(t.token)
		switch {
		case err != nil:
			return stop(4, "gc sling of %s exited %d for %s, and whether it poured could not be read (%v), so nothing more is written. The next Accept finishes acceptance %s once the store answers: gctk bead accept %s", formula, res.Code, bead, err, t.token, t.rec.Question)
		case root != "":
			r.say("gc sling of %s exited %d for %s, but root %s carries acceptance %s, so the start landed", formula, res.Code, bead, root, t.token)
		default:
			back := r.reopen("Accept's sling of "+formula+" landed no pour, so the question stands", t.rec.Question)
			why := fmt.Sprintf("gc sling of %s failed (%s) and landed no pour under acceptance %s", formula, res.Failure(), t.token)
			if res.Code == 3 {
				why = formula + " already runs at " + bead + " from another start, which Gas City's launch lock refused to start twice"
			}
			return stop(1, "%s. Nothing is started.%s Try it again, or Discuss it: gc-helm engage %s", why, back, bead)
		}
	}
	return r.landed(t, fmt.Sprintf("Accept started %s (acceptance %s)%s", formula, t.token, reasonOf(t.reason)),
		"started "+formula+" at "+bead)
}

// finish lifts the hold and clears the record with no second sling, and none
// of the checks that guard a start, when a root under the token landed, and
// otherwise makes the start with the vars the acceptance records, whoever runs
// it. Vars given now that differ from those are refused, since an acceptance
// starts the input it was accepted with.
func (startAct) finish(r *Recommendations, t *taking) error {
	root, err := r.tokenRoot(t.token)
	switch {
	case err != nil:
		return stop(4, "could not search for a root of acceptance %s on %s (%v), which proves nothing, so nothing is started or written. Run it again once the store answers: gctk bead accept %s", t.token, t.bead, err, t.rec.Question)
	case root != "":
		t.out.Root = root
		if len(t.given) > 0 {
			r.say("root %s keeps the vars it was poured with, so the --var given here does not reach it", root)
		}
		return r.landed(t, fmt.Sprintf("Accept started %s (acceptance %s)%s", t.act.Formula, t.token, reasonOf(t.reason)),
			"started "+t.act.Formula+" at "+t.bead)
	}
	if len(t.given) > 0 && !slices.Equal(merged(t.act.Vars, t.given), t.act.Vars) {
		return stop(4, "acceptance %s on %s was accepted with %s, and this run was given %s. An acceptance starts the input it was accepted with, so nothing is started or written. Finish it as accepted, with those vars or none: gctk bead accept %s. To start other vars, reopen the question first: gc bd reopen %s", t.token, t.bead, varsSaid(t.act.Vars), varsSaid(t.given), t.rec.Question, t.rec.Question)
	}
	if len(t.act.Vars) > 0 {
		r.say("acceptance %s slings the vars it was accepted with: %s", t.token, varsSaid(t.act.Vars))
	}
	return startAct{}.make(r, t)
}
