// Package record is the arm on a bead armed to start by itself: the keys it is
// stored in, which this package owns, the arm they decode to, and every write
// to them (docs/gctk-architecture.md, "The ledger"). The arm's verbs and its
// start ask it, in services/gctk/arm, and so does waits, for the arm gctk bead
// holds prints, failure, which files a tracker armed in its create, and branch,
// which files a request that waits armed for the refinery. It asks no other
// domain.
//
// The keys keep the spellings the arms already in the stores carry, so an arm
// written before this package owned them reads as one written after.
// Readers outside gctk's bead domain still read them as they did, under the
// debt docs/gctk-architecture.md records.
package record

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

var (
	targetKey = ledger.Declare("gc.dispatch_when_ready", ledger.String,
		"The pool or agent an armed bead is slung or handed to once nothing holds it. Its presence is the arm. "+
			"gctk bead arm writes it with the rest of the arm, and so does gctk failure file in the create of each tracker it files. "+
			"gctk bead disarm and the start clear them together.",
		ledger.Warrant("deferred-dispatch-residual"))
	argsKey = ledger.Declare("gc.dispatch_when_ready_args", ledger.String,
		`The formula the arm pours, as the JSON array of sling arguments that names it: ["--on","<formula>"] `+
			`or ["--on=<formula>"], or [] or absent for the target's default formula, read at each start. `+
			`["--no-formula"] pours nothing: the start hands the bead to the named agent the arm names, in the form that agent takes a bead. `+
			"Any other value is a record the start reports as malformed and slings nothing on.")
	armedByKey = ledger.Declare("gc.dispatch_when_ready_armed_by", ledger.String,
		"Who armed the bead.")
	armedAtKey = ledger.Declare("gc.dispatch_when_ready_armed_at", ledger.String,
		"When the bead was armed, in RFC 3339 UTC, which gctk bead arm writes to the nanosecond. The title of "+
			"every root the start pours for the arm carries it, in the token arm:<bead>@<armed at>. The bead's "+
			"dispatch lock writes its arms one after the other, and the nanosecond keeps each arm's token apart "+
			"from the token of any arm written before it.")
	reasonKey = ledger.Declare("gc.dispatch_when_ready_reason", ledger.String,
		"Why the bead was armed, as free text.")
	failCountKey = ledger.Declare("gc.dispatch_when_ready_fail_count", ledger.String,
		"The sling attempts the start has made on the arm, as a decimal integer, raised in one write before "+
			"each sling. At the cap, GC_MAX_DISPATCH_SLING_FAILURES (3 by default), the start asks a person "+
			"instead of slinging. Absent means none.")
)

// Arm is a bead's arm, each field as the store holds it, which is what gctk
// bead holds prints: the pool or agent it slings to, the sling arguments that
// name its formula, why and by whom it was armed and when, and the attempts
// made on it. Its methods are the values the start acts on, decoded from them.
type Arm struct {
	Target    string `json:"target,omitempty"`
	Args      string `json:"args,omitempty"`
	Reason    string `json:"reason,omitempty"`
	ArmedBy   string `json:"armed_by,omitempty"`
	ArmedAt   string `json:"armed_at,omitempty"`
	FailCount string `json:"fail_count,omitempty"`

	formula   string
	handOff   bool
	attempts  int
	malformed string
}

// Formula is the formula the arm names, empty when it names none, so a start
// pours the target's default, or when it is a hand-off.
func (a *Arm) Formula() string { return a.formula }

// HandOff reports whether the arm pours nothing and hands the bead to the named
// agent it names, in the form that agent takes a bead.
func (a *Arm) HandOff() bool { return a.handOff }

// Course says where a start sends the bead, worded to follow "armed": "to be
// handed to" the agent for a hand-off, and otherwise "for" the target "on" the
// formula, or on its default formula when the arm names none.
func (a *Arm) Course() string {
	target := strings.TrimSpace(a.Target)
	if target == "" {
		target = "no target"
	}
	if a.handOff {
		return "to be handed to " + target
	}
	formula := a.formula
	if formula == "" {
		formula = "its default formula"
	}
	return "for " + target + " on " + formula
}

// Attempts is the sling attempts made on the arm.
func (a *Arm) Attempts() int { return a.attempts }

// Capped reports whether the attempts have reached the cap, at which a start
// asks a person instead of slinging.
func (a *Arm) Capped() bool { return a.attempts >= Cap() }

// Malformed says why the stored arm does not decode, and is empty when it
// does. A start slings no malformed arm.
func (a *Arm) Malformed() string { return a.malformed }

// Of is the bead's arm, nil when it carries none: an arm is the presence of its
// target.
func Of(r *ledger.Record) *Arm {
	target, held, _ := targetKey.Get(r) // a String key's stored text always decodes
	if !held {
		return nil
	}
	a := &Arm{Target: target}
	for _, f := range []struct {
		k   ledger.Key[string]
		dst *string
	}{{argsKey, &a.Args}, {reasonKey, &a.Reason}, {armedByKey, &a.ArmedBy}, {armedAtKey, &a.ArmedAt},
		{failCountKey, &a.FailCount}} {
		*f.dst, _, _ = f.k.Get(r)
	}
	var bad []string
	if strings.TrimSpace(a.ArmedAt) == "" {
		bad = append(bad, "it records no arm time, which the token on its pours is made from")
	}
	var err error
	if a.formula, a.handOff, err = argsOf(a.Args); err != nil {
		bad = append(bad, err.Error())
	}
	if a.attempts, err = attemptsOf(a.FailCount); err != nil {
		bad = append(bad, err.Error())
	}
	a.malformed = strings.Join(bad, "; ")
	return a
}

// noFormula is the one sling argument of a hand-off's arm, gc sling's own flag
// for a bead sent with no formula.
const noFormula = "--no-formula"

// argsOf is what a stored argument list asks of a start: the formula it names,
// --on and its value or --on=<formula>, or none for an empty or absent list, so
// the target's default; or a hand-off, for --no-formula alone. Any other value
// is no arm the start can send.
func argsOf(text string) (string, bool, error) {
	if strings.TrimSpace(text) == "" {
		return "", false, nil
	}
	var args []string
	if err := json.Unmarshal([]byte(text), &args); err != nil {
		return "", false, fmt.Errorf("its sling arguments %q do not decode as a JSON array of strings", text)
	}
	switch {
	case len(args) == 0:
		return "", false, nil
	case len(args) == 1 && args[0] == noFormula:
		return "", true, nil
	case len(args) == 2 && args[0] == "--on" && strings.TrimSpace(args[1]) != "":
		return strings.TrimSpace(args[1]), false, nil
	case len(args) == 1 && strings.HasPrefix(args[0], "--on=") && strings.TrimSpace(args[0][len("--on="):]) != "":
		return strings.TrimSpace(args[0][len("--on="):]), false, nil
	}
	return "", false, fmt.Errorf("its sling arguments %s name no formula alone and are no hand-off (%s alone), and an arm passes nothing else", text, noFormula)
}

// attemptsOf is a stored count of attempts, none when it is absent.
func attemptsOf(text string) (int, error) {
	if strings.TrimSpace(text) == "" {
		return 0, nil
	}
	n, err := strconv.Atoi(strings.TrimSpace(text))
	if err != nil || n < 0 {
		return 0, fmt.Errorf("its attempts %q are not a count", text)
	}
	return n, nil
}

// Present reports whether the bead carries any of the arm's keys, an arm or a
// part one left.
func Present(r *ledger.Record) bool {
	for _, k := range []ledger.Key[string]{targetKey, argsKey, armedByKey, armedAtKey, reasonKey, failCountKey} {
		if _, held, _ := k.Get(r); held {
			return true
		}
	}
	return false
}

// Cap is the attempts at which a start asks a person instead of slinging:
// GC_MAX_DISPATCH_SLING_FAILURES, or 3 when it is unset or not a whole number.
func Cap() int {
	n, err := strconv.Atoi(strings.TrimSpace(os.Getenv("GC_MAX_DISPATCH_SLING_FAILURES")))
	if err != nil || n < 0 {
		return 3
	}
	return n
}

// Armed selects the beads that carry an arm.
func Armed() ledger.Selection { return ledger.Carrying(targetKey) }

// Ready reads the armed beads the store reports ready under rule, by bd's own
// readiness.
func Ready(l *ledger.Ledger, rule ledger.ServeRule) ([]*ledger.Record, error) {
	return ledger.Ready(l, targetKey, rule)
}

// ArmedAt is the time an arm records for t: RFC 3339 in UTC, with all nine
// digits of the nanosecond. The time is the arm's half of the token on its
// pours, so two arms of one bead must not share one, or the start would read
// the earlier arm's pour as the later arm's. Whole seconds would let two arms
// written within one second share it.
func ArmedAt(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05.000000000Z07:00") }

// Set adds the arm to w: its target, the formula it pours, why and by whom it
// was armed and when, and no attempts.
func Set(w *ledger.Write, target, formula, reason, armedBy, armedAt string) {
	args, _ := json.Marshal([]string{"--on", formula}) // a list of strings always encodes
	targetKey.Set(w, target)
	argsKey.Set(w, string(args))
	armedByKey.Set(w, armedBy)
	armedAtKey.Set(w, armedAt)
	reasonKey.Set(w, reason)
	failCountKey.Clear(w)
}

// SetHandOff adds a hand-off's arm to w: the named agent a start hands the bead
// to, why and by whom it was armed and when, and no attempts.
func SetHandOff(w *ledger.Write, agent, reason, armedBy, armedAt string) {
	args, _ := json.Marshal([]string{noFormula}) // a list of strings always encodes
	targetKey.Set(w, agent)
	argsKey.Set(w, string(args))
	armedByKey.Set(w, armedBy)
	armedAtKey.Set(w, armedAt)
	reasonKey.Set(w, reason)
	failCountKey.Clear(w)
}

// File adds the arm to f, the filing of a new bead, so the bead is armed from
// the create that files it: its target, why and by whom it was armed and when.
// It names no formula, so each start pours the target's default, as a sling
// that names none does. A new bead carries no attempts.
func File(f *ledger.Filing, target, reason, armedBy, armedAt string) {
	targetKey.Set(f, target)
	armedByKey.Set(f, armedBy)
	armedAtKey.Set(f, armedAt)
	reasonKey.Set(f, reason)
}

// FileHandOff adds a hand-off's arm to f, the filing of a new bead, so the bead
// is handed to the named agent agent once nothing holds it, from the create
// that files it: why and by whom it was armed and when.
func FileHandOff(f *ledger.Filing, agent, reason, armedBy, armedAt string) {
	args, _ := json.Marshal([]string{noFormula}) // a list of strings always encodes
	targetKey.Set(f, agent)
	argsKey.Set(f, string(args))
	armedByKey.Set(f, armedBy)
	armedAtKey.Set(f, armedAt)
	reasonKey.Set(f, reason)
}

// SetAttempts adds the count of attempts to w.
func SetAttempts(w *ledger.Write, n int) { failCountKey.Set(w, strconv.Itoa(n)) }

// Clear adds the removal of the whole arm to w.
func Clear(w *ledger.Write) {
	for _, k := range []ledger.Key[string]{targetKey, argsKey, armedByKey, armedAtKey, reasonKey, failCountKey} {
		k.Clear(w)
	}
}
