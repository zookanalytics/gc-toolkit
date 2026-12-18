package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	"github.com/zookanalytics/gc-toolkit/services/gctk/recommendation"
)

// recommendations builds the recommendation domain's verbs over the store l:
// the runtime and the formula read it reaches, the rig a sling runs under, the
// city's live sessions, and the log.
func recommendations(l *ledger.Ledger, rt *gascity.City, rig string, log func(string)) *recommendation.Recommendations {
	return &recommendation.Recommendations{
		Ledger: l, Runtime: rt, Rig: rig, Now: time.Now, Log: log,
		RequiredVars: rt.RequiredVars,
		Sessions: func() ([]gascity.Session, error) {
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			return rt.Sessions(ctx)
		},
	}
}

const beadRecommendLong = `Records on <bead> the one course recommended on the question it puts to the
operator: --sentence says in one line what the operator's yes does, --gate
names the question, and --formula the formula a yes starts on <bead>, with each
--var of it the recommender chose. A question that already holds work that
goes on once it is answered, such as an arm behind it, a merge it holds or a
run parked on it, takes the sentence alone, and the yes is the whole act. The
board offers Accept beside the question from this record, and gctk bead accept
takes it. One write records it, replacing any recommendation <bead> carried,
under the bead's acceptance lock, which Accept holds too, so it refuses while
an Accept, a placement or a first reaction holds the lock.

It refuses a question that is not an open human gate holding <bead> and no
other open bead, a sentence that is empty, more than one line or longer than
140 characters, a formula the city does not resolve or one given without a var
it requires that has no default, a var given twice, and a formula on a bead
with a route or an arm, which the question's answer would free beside Accept's
own start. File
the question first, with human-gate.sh or the native gate create, and record
against the gate it prints.

--db names the store, a store's .beads directory. Without it the store is the
one gc routes <bead> to.

exit: 0 recorded
      2 usage, or a var the formula requires is missing
      4 refused, or the write did not land: the message says why`

func newBeadRecommendCmd(stdout, stderr io.Writer) *cobra.Command {
	var req recommendation.RecordRequest
	var db string
	cmd := &cobra.Command{
		Use:   "recommend <bead> --gate <question> --sentence <what a yes does> [--formula <name> [--var <key>=<value>]...] [--db <path>]",
		Short: "record the one course recommended on the question a bead puts to the operator, which the board's Accept takes",
		Long:  beadRecommendLong,
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			const prog = "gctk bead recommend"
			req.Bead = strings.TrimSpace(args[0])
			if req.Bead == "" {
				return errors.New("name the bead: gctk bead recommend <bead> --gate <question> --sentence <what a yes does>")
			}
			if _, err := req.Check(); err != nil {
				return refusedExit(err, stderr, prog)
			}
			rt := gascity.New()
			l, err := ledger.Open(db, req.Bead)
			if err != nil {
				fmt.Fprintf(stderr, "%s: could not open %s's store (%v). Nothing recorded\n", prog, req.Bead, err)
				return exit(4)
			}
			rec, err := recommendations(l, rt, strings.TrimSpace(os.Getenv("GC_RIG")), nil).RecordLocked(req)
			if err != nil {
				return refusedExit(err, stderr, prog)
			}
			does := "a yes starts " + rec.Formula
			if rec.Formula == "" {
				does = "it names no formula, so a yes only answers the question"
			}
			fmt.Fprintf(stdout, "%s: recorded on %s, for the question %s: %s (%s)\n", prog, req.Bead, rec.Gate, rec.Sentence, does)
			return nil
		},
	}
	f := cmd.Flags()
	f.StringVar(&req.Gate, "gate", "", "the question the recommendation answers, an open human gate that holds the bead")
	f.StringVar(&req.Sentence, "sentence", "", "what the operator's yes does, in one line of at most 140 characters")
	f.StringVar(&req.Formula, "formula", "", "the formula a yes starts on the bead; none when the question already holds the work that goes on")
	f.StringArrayVar(&req.Vars, "var", nil, "a var of the formula the recommender chose, <key>=<value>, repeatable")
	f.StringVar(&db, "db", "", "the store, a store's .beads directory")
	return cmd
}

const beadAcceptLong = `Answers the question <bead>'s recommendation names with the operator's yes,
and starts the recommendation's formula on <bead>, once. The board's Accept
runs it naming the question its row showed, and a sitting's sign-off runs it
naming the question its ruling answers, with --conversation naming the
sitting's own conversation, which it then does not warn of as a live sitting
on the bead, and a --var for each var the ruling settled, which takes the
place of the recommendation's var of that key.

It takes the recommendation while its question is an open human gate that
holds <bead> and no other open bead, and, with a formula, while nothing but
that question holds <bead>, as gctk bead holds reads it, and no route or arm is
on it. A wait onto an open conversation that tracks <bead>, which holds the
merge of the pull request <bead> anchors, holds nothing here. It runs under the
bead's acceptance lock, from its live read to its last write, and refuses while
another Accept holds it. It records the acceptance's input on the question (its
token, the formula and each var), answers it
"ruled: accepted: <sentence> accept:<token>", and reads which answer the
question took: bd's resolve exits 0 on a gate already closed, so that read
tells this answer from one that reached it first, and the first stands. With no
formula that is the whole act, and the work the question held goes on by its
own wait. With a formula it reads again that nothing but the question holds
<bead>, slings the formula titled "<formula> accept:<token>" with its vars,
lifts <bead>'s hold:mayor, since an Accept is a placement, and clears the
recommendation last. Something else holding <bead> by then, or a sling that
poured nothing, opens the question again. A run that stopped after its answer
leaves an unfinished acceptance, which the next Accept finishes under the same
token: it slings only when no root carries the token, slings the vars the
acceptance recorded, and refuses a --var that differs from them.

--dry-run prints what Accept would do now as one JSON object, and writes
nothing: the recommendation, where its question stands, what else holds
<bead>, its route or arm, what a yes to a recommendation with no formula lets go
on, and whether Accept takes it and why not. --answering names a question the
caller answers before it runs Accept, which the dry run does not count as
holding <bead>.

<bead> may name a question, which names the one bead waiting on it. Accept,
and its dry run, then take that bead's recommendation only while it answers
that question, since a yes to one question is no yes to another. <bead> may
name a conversation, which names the bead it tracks. A pull request's number
or URL, and a closed bead, name the live bead gc-helm.sh resolve names, which
needs GCTK_SCRIPTS_DIR. --db names the store, a store's .beads directory.
Without it the store is the one gc routes the bead to.

exit: 0 accepted, or an acceptance an earlier Accept left was finished; with
        --dry-run, the answer was read
      1 the sling poured nothing, and the question is open again
      2 usage, or the bead carries no recommendation
      3 the acceptance lock could not be taken
      4 refused, or a step did not land: the message says what did and what runs it again`

func newBeadAcceptCmd(stdout, stderr io.Writer) *cobra.Command {
	var req recommendation.AcceptRequest
	var db string
	var dryRun bool
	var answering []string
	cmd := &cobra.Command{
		Use:   "accept <bead> [--reason <text>] [--conversation <task>] [--var <key>=<value>]... [--dry-run [--answering <question>]...] [--db <path>]",
		Short: "answer a question with the operator's yes to its bead's recommendation, and start its formula, once",
		Long:  beadAcceptLong,
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			const prog = "gctk bead accept"
			ref := strings.TrimSpace(args[0])
			if ref == "" {
				return errors.New("name the bead: gctk bead accept <bead>")
			}
			if len(answering) > 0 && !dryRun {
				return errors.New("--answering reads with --dry-run alone: Accept itself reads what holds the bead as it stands")
			}
			if err := recommendation.CheckVars(req.Vars); err != nil {
				return refusedExit(err, stderr, prog)
			}
			rt := gascity.New()
			if recommendation.IsPRReference(ref) {
				id, err := recommendation.Resolve(rt, ref)
				if err != nil {
					fmt.Fprintf(stderr, "%s: %v. Nothing started\n", prog, err)
					return exit(4)
				}
				ref = id
			}
			r, err := acceptOn(ref, db, rt, stderr, prog)
			if err != nil {
				fmt.Fprintf(stderr, "%s: %v. Nothing started\n", prog, err)
				return exit(4)
			}
			subject, question, err := r.Subject(ref)
			if err != nil {
				return refusedExit(err, stderr, prog)
			}
			if db == "" && storePrefix(subject) != storePrefix(ref) {
				if r, err = acceptOn(subject, "", rt, stderr, prog); err != nil {
					fmt.Fprintf(stderr, "%s: %v. Nothing started\n", prog, err)
					return exit(4)
				}
			}
			if dryRun {
				return acceptDryRun(r, subject, question, answering, stdout, stderr, prog)
			}
			req.Bead, req.Question = subject, question
			out, err := r.Accept(req)
			if err != nil {
				return refusedExit(err, stderr, prog)
			}
			rec := out.Recommendation
			switch {
			case out.Root != "":
				fmt.Fprintf(stdout, "%s: acceptance %s had already started %s at %s (root %s); finished it, starting nothing\n", prog, out.Token, rec.Formula, subject, out.Root)
			case rec.Formula == "":
				fmt.Fprintf(stdout, "%s: answered %s with the operator's yes to %s's recommendation (acceptance %s): %s. It names no formula, so the work the question held goes on by its own wait\n", prog, rec.Gate, subject, out.Token, rec.Sentence)
			default:
				fmt.Fprintf(stdout, "%s: answered %s with the operator's yes to %s's recommendation (acceptance %s): %s. Started %s\n", prog, rec.Gate, subject, out.Token, rec.Sentence, rec.Formula)
			}
			return nil
		},
	}
	f := cmd.Flags()
	f.StringVar(&req.Reason, "reason", "", "why the recommendation is taken, which the note on the bead carries")
	f.StringVar(&req.Conversation, "conversation", "", "the conversation whose sitting's sign-off runs this Accept")
	f.StringArrayVar(&req.Vars, "var", nil, "a var the formula's sling carries, <key>=<value>, repeatable")
	f.BoolVar(&dryRun, "dry-run", false, "print what Accept would do now as one JSON object, and write nothing")
	f.StringArrayVar(&answering, "answering", nil, "with --dry-run, a question the caller answers before it runs Accept, repeatable")
	f.StringVar(&db, "db", "", "the store, a store's .beads directory")
	return cmd
}

// acceptDryRun prints the offer Accept reads for subject, to a call that named
// question or, when it is empty, the bead, as one JSON object.
func acceptDryRun(r *recommendation.Recommendations, subject, question string, answering []string, stdout, stderr io.Writer, prog string) error {
	s, err := recommendation.Read(r.Ledger, subject)
	if err != nil {
		fmt.Fprintf(stderr, "%s: could not read %s: the store did not answer (%v)\n", prog, subject, err)
		return exit(4)
	}
	o, err := s.Offer(subject, answering...)
	if err != nil {
		fmt.Fprintf(stderr, "%s: could not read %s's recommendation (%v)\n", prog, subject, err)
		return exit(4)
	}
	raw, err := json.Marshal(o.For(question))
	if err != nil {
		fmt.Fprintf(stderr, "%s: %v\n", prog, err)
		return exit(4)
	}
	fmt.Fprintln(stdout, string(raw))
	return nil
}

// acceptOn builds the recommendation domain's verbs for an acceptance on bead:
// its store, db or the one gc routes the bead to, and the rig whose prefix
// begins its id, which the sling runs under.
func acceptOn(bead, db string, rt *gascity.City, stderr io.Writer, prog string) (*recommendation.Recommendations, error) {
	l, err := ledger.Open(db, bead)
	if err != nil {
		return nil, fmt.Errorf("could not open %s's store (%v)", bead, err)
	}
	rig := strings.TrimSpace(os.Getenv("GC_RIG"))
	if name, _, err := rigOf(rt, bead); err == nil {
		rig = name
	}
	return recommendations(l, rt, rig, func(line string) { fmt.Fprintf(stderr, "%s: %s\n", prog, line) }), nil
}

// refusedExit prints why a call went no further and gives its exit.
func refusedExit(err error, stderr io.Writer, prog string) error {
	var u *recommendation.Refused
	if errors.As(err, &u) {
		fmt.Fprintf(stderr, "%s: %s\n", prog, u.Msg)
		return exit(u.Code)
	}
	fmt.Fprintf(stderr, "%s: %v\n", prog, err)
	return exit(4)
}

// storePrefix is the store prefix a bead's id begins with.
func storePrefix(id string) string {
	p, _, _ := strings.Cut(id, "-")
	return p
}
