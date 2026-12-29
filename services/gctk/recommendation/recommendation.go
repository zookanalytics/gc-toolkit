// Package recommendation is the one course an agent recommends on a question
// it puts to the operator, recorded on the bead the question holds, and the
// operator's Accept of it (docs/human-engagement.md). A recommendation is one
// sentence that says what the operator's yes does, the question it answers, an
// open human gate that blocks the bead and no other open bead, and the act the
// yes makes. Each act is one definition (act.go): an answer, whose yes only
// answers the question because the question already holds work that goes on
// once it is answered, such as an arm behind it, a merge it holds or a run
// parked on it, a start, whose yes starts a formula on the bead, and a close,
// whose yes closes the bead through the pack's disposition writer (close.go).
//
// `gctk bead recommend` records one (Record), and `gctk bead accept` takes one
// (Accept). Read is the rule Accept's live read and the board share: whether
// Accept takes a bead's recommendation now, what else holds the bead, what a
// yes to it does, and whether that yes carries the bead on.
//
// A recommendation acts only through its own question. Accept takes it only
// while that question is open, or closed by Accept's own answer, so another
// answer to the question leaves the record inert, and the bead's next
// recommendation replaces it.
//
// It asks waits what holds a bead and which runs work it, the arm's record
// whether a bead is armed and whether a pour failed, the PR record which pull
// request a bead anchors and whether its merge landed, conversation which tasks
// are conversations, and person which beads are human gates. The reaction
// domain asks it to record a first reaction's recommendation.
package recommendation

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

// The keys this package owns.
var (
	recommendationKey = ledger.Declare("gc.recommendation", ledger.JSON[Recommendation](),
		"The one course recommended on a question the bead puts to the operator: a JSON object "+
			"{sentence, question, act}. sentence says in one line what the operator's yes does; question is "+
			"the question, an open human gate that blocks the bead and no other open bead; act is the act the "+
			"yes makes, {name, ...}, with the keys that act takes and no others, as gctk bead recommend --help "+
			"gives each act. A record with no act, a field or key it does not take, or an act no definition "+
			"holds does not decode, and Accept, the board and a sign-off refuse it. gctk bead recommend writes "+
			"it, replacing any record the bead carried, and gctk bead accept clears it once its act is made. "+
			"Accept and the board act on it only through its own question, so a record whose question another "+
			"answer closed is inert. Absent, the bead carries no recommendation.")
	acceptanceKey = ledger.Declare("gc.acceptance", ledger.JSON[acceptance](),
		"On the question a recommendation names, the acceptance that answers it: a JSON object {token, act}, "+
			"with act the act as accepted, a start's vars merged with those its caller settled. gctk bead accept "+
			"writes it before the answer that names the token, and a run that finishes that acceptance reads "+
			"the act from it, never from the recommendation or its caller, so a finishing run given no var "+
			"makes what the operator accepted. A record whose token no answer on the question names binds "+
			"nothing, and the next acceptance overwrites it. Never cleared.")
	routedToKey = ledger.ReadOnly("gc.routed_to", ledger.String,
		"The pool queue a bead is routed to. A recommendation whose act carries the bead on is refused on a "+
			"routed bead, because the answer would free it to that pool beside Accept's own act.")
	rootBeadKey = ledger.ReadOnly("gc.root_bead_id", ledger.String,
		"Accept's search for the root its token titled passes over a step, whose title can repeat its root's.")
)

// Recommendation is the one course recommended on a question, as the bead
// records it.
type Recommendation struct {
	Sentence string `json:"sentence"`
	Question string `json:"question"`
	Act      Act    `json:"act"`
}

// UnmarshalJSON refuses a record that names no act or carries a field other
// than sentence, question and act, and reads its act through its definition.
func (rec *Recommendation) UnmarshalJSON(raw []byte) error {
	if err := strictFields(raw, "the recommendation", []string{"act"}, "sentence", "question"); err != nil {
		return err
	}
	type plain Recommendation
	var p plain
	if err := json.Unmarshal(raw, &p); err != nil {
		return err
	}
	*rec = Recommendation(p)
	return nil
}

// acceptance is one acceptance, as its question records it.
type acceptance struct {
	Token string `json:"token"`
	Act   Act    `json:"act"`
}

// UnmarshalJSON refuses an acceptance that names no token or no act, or
// carries another field, and reads its act through its definition.
func (in *acceptance) UnmarshalJSON(raw []byte) error {
	if err := strictFields(raw, "the acceptance", []string{"token", "act"}); err != nil {
		return err
	}
	type plain acceptance
	var p plain
	if err := json.Unmarshal(raw, &p); err != nil {
		return err
	}
	*in = acceptance(p)
	return nil
}

// SentenceLimit is the most characters a recommendation's sentence holds: one
// line the board shows beside Accept.
const SentenceLimit = 140

// Recommendations is the domain's verbs over one store: its ledger, the Gas City
// a sling and a formula's read reach, and the caller's rig, which names the rig
// a sling runs under.
type Recommendations struct {
	Ledger  *ledger.Ledger
	Runtime gascity.Runtime
	// RequiredVars names the vars a pour of the formula must be given, and fails
	// for a formula the city does not resolve, as `gc formula show` reads it.
	RequiredVars func(formula string) ([]string, error)
	// Sessions reads the city's live sessions, which an acceptance warns of
	// when one holds a conversation on its bead, nil to warn of none.
	Sessions func() ([]gascity.Session, error)
	// Rig is the rig a sling runs under, empty when the caller names none.
	Rig string
	// Now is the clock a note's time is read from.
	Now func() time.Time
	// Log takes each line the verb says as it goes, nil for none.
	Log func(string)
}

func (r *Recommendations) say(format string, args ...any) {
	if r.Log != nil {
		r.Log(fmt.Sprintf(format, args...))
	}
}

// Refused is a call that went no further, with the exit the command gives it:
// 2 for a call refused for what it asks or a bead with no recommendation, 3 for
// a lock that could not be taken, 4 for a refusal or a step that did not land,
// and 1 for a sling that poured nothing. Msg says what landed and what runs it
// again.
type Refused struct {
	Code int
	Msg  string
}

func (e *Refused) Error() string { return e.Msg }

func stop(code int, format string, args ...any) error {
	return &Refused{Code: code, Msg: fmt.Sprintf(format, args...)}
}

// varForm is a var a caller settled: a key, then = and its value, on one line.
var varForm = regexp.MustCompile(`^[^=\n][^\n]*=[^\n]*$`)

// CheckVars refuses, with exit 2, a var that is not <key>=<value> on one line.
func CheckVars(vars []string) error {
	for _, v := range vars {
		if !varForm.MatchString(v) {
			return stop(2, "--var takes <key>=<value> on one line, not %q", v)
		}
	}
	return nil
}

// checkSentence refuses, with exit 2, a sentence that is empty, longer than one
// line or longer than SentenceLimit characters.
func checkSentence(s string) error {
	switch {
	case strings.TrimSpace(s) == "":
		return stop(2, "--sentence says what the operator's yes does, and it is empty")
	case strings.ContainsAny(s, "\n\r"):
		return stop(2, "--sentence is one line, and %q holds a line break", s)
	case utf8.RuneCountInString(s) > SentenceLimit:
		return stop(2, "--sentence is at most %d characters, the line the board shows beside Accept, and %q has %d", SentenceLimit, s, utf8.RuneCountInString(s))
	}
	return nil
}

// Of is the recommendation the bead's row records, nil when it records none. A
// record that does not decode, names no question or names no act is an error.
func Of(row *ledger.Record) (*Recommendation, error) {
	rec, ok, err := recommendationKey.Get(row)
	switch {
	case err != nil:
		return nil, err
	case !ok:
		return nil, nil
	case strings.TrimSpace(rec.Question) == "":
		return nil, fmt.Errorf("%s's %s names no question", row.ID, recommendationKey.Name())
	}
	return &rec, nil
}

// answerForm is Accept's answer on a question: the sentence it accepted and its
// token, sixteen hex digits.
var answerForm = regexp.MustCompile(`^ruled: accepted: (.*) accept:([0-9a-f]{16})$`)

// acceptAnswer is Accept's answer on a question for the sentence and token.
func acceptAnswer(sentence, token string) string {
	return "ruled: accepted: " + sentence + " accept:" + token
}

// AcceptToken is the token of Accept's answer a close reason records, and
// whether the reason is one: the line `ruled: accepted: <sentence>
// accept:<token>`.
func AcceptToken(closeReason string) (string, bool) {
	m := answerForm.FindStringSubmatch(strings.TrimSpace(closeReason))
	if m == nil {
		return "", false
	}
	return m[2], true
}

// newToken is a token unique to one acceptance, sixteen hex digits, fixed in
// length so no token is another's prefix in a title search.
func newToken() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// readBead is the bead's record, closed or not, nil when the store does not
// hold it.
func (r *Recommendations) readBead(id string) (*ledger.Record, error) {
	rows, err := r.Ledger.Find(ledger.ByID(id).WithClosed())
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		if row.ID == id {
			return row, nil
		}
	}
	return nil, nil
}

// varsSaid is vars as a sling carries them, for a message.
func varsSaid(vars []string) string {
	if len(vars) == 0 {
		return "no --var"
	}
	return "--var " + strings.Join(vars, " --var ")
}

func nonBlank(s, otherwise string) string {
	if strings.TrimSpace(s) == "" {
		return otherwise
	}
	return s
}
