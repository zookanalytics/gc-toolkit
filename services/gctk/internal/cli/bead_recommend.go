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
names the question, and --act names the act the yes makes, with the flags that
act takes. The table below gives each act: its flags, when to record it and
what a yes to it does. The board offers Accept beside the question from this
record, and gctk bead accept takes it. One write records it, replacing any
recommendation <bead> carried, under the bead's acceptance lock, which Accept
holds too, so it refuses while an Accept, a placement or a first reaction
holds the lock.

It refuses, before it reads anything, a call with no --act, an act the table
does not give, a flag the act does not take, and a sentence that is empty,
more than one line or longer than 140 characters. It then refuses a question
that is not an open human gate holding <bead> and no other open bead, and what
the act refuses when recorded, such as a start on a bead in the city's own
store or in no rig's, which Accept's sling would find no target for, a start's
formula the city does not resolve, one given without a var it requires that
has no default, and a start on a bead with a route or an arm, which the
question's answer would free beside Accept's own start. A close is refused on a bead that is assigned, is a
step or a workflow root, records a pull request whose merge has not landed or
work of its own, carries a route or an arm, is held by more than its question,
or, as not needed, holds an open bead, and on one the disposition writer's own
check refuses (bead-rehome.sh --check), which runs from the pack's scripts
directory GCTK_SCRIPTS_DIR names. A close records a digest of <bead>'s title,
description, notes and comment count, and the board's Accept refuses it once
<bead> has changed. So record a close after every other write to <bead>. File
the question first, with human-gate.sh or the native gate create, and record
against the gate it prints.

--db names the store, a store's .beads directory. Without it the store is the
one gc routes <bead> to.

exit: 0 recorded
      2 usage, or a var the formula requires is missing
      4 refused, or the write did not land: the message says why`

func newBeadRecommendCmd(stdout, stderr io.Writer) *cobra.Command {
	var req recommendation.RecordRequest
	var db, act string
	// The flags of the acts' keys, as the definitions declare them, each read
	// only when the caller gave it.
	one, many := map[string]*string{}, map[string]*[]string{}
	cmd := &cobra.Command{
		Use:   "recommend <bead> --gate <question> --sentence <what a yes does> --act <act> [<its flags>] [--db <path>]",
		Short: "record the one course recommended on the question a bead puts to the operator, which the board's Accept takes",
		Long:  beadRecommendLong + "\n\n" + actsTable(),
		Args:  cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			const prog = "gctk bead recommend"
			req.Bead = strings.TrimSpace(args[0])
			if req.Bead == "" {
				return errors.New("name the bead: gctk bead recommend <bead> --gate <question> --sentence <what a yes does> --act <act>")
			}
			given := map[string][]string{}
			for name, v := range one {
				if c.Flags().Changed(name) {
					given[name] = []string{*v}
				}
			}
			for name, v := range many {
				if c.Flags().Changed(name) {
					given[name] = *v
				}
			}
			a, err := recommendation.ActFrom(act, given)
			if err != nil {
				return refusedExit(err, stderr, prog)
			}
			req.Act = a
			if _, err := req.Check(); err != nil {
				return refusedExit(err, stderr, prog)
			}
			rt := gascity.New()
			l, err := ledger.Open(db, req.Bead)
			if err != nil {
				fmt.Fprintf(stderr, "%s: could not open %s's store (%v). Nothing recorded\n", prog, req.Bead, err)
				return exit(4)
			}
			got, err := recommendations(l, rt, strings.TrimSpace(os.Getenv("GC_RIG")), nil).RecordLocked(req)
			if err != nil {
				return refusedExit(err, stderr, prog)
			}
			rec := got.Recommendation
			fmt.Fprintf(stdout, "%s: recorded on %s, for the question %s: %s (after a yes: %s)\n", prog, req.Bead, rec.Question, rec.Sentence, got.AfterYes)
			return nil
		},
	}
	f := cmd.Flags()
	f.StringVar(&req.Question, "gate", "", "the question the recommendation answers, an open human gate that holds the bead")
	f.StringVar(&req.Sentence, "sentence", "", "what the operator's yes does, in one line of at most 140 characters")
	f.StringVar(&act, "act", "", "the act the operator's yes makes: "+strings.Join(recommendation.ActNames(), ", ")+", each in the table above")
	for _, fl := range recommendation.ActFlags() {
		if fl.Many {
			many[fl.Name] = f.StringArray(fl.Name, nil, fl.Usage+", repeatable")
			continue
		}
		one[fl.Name] = f.String(fl.Name, "", fl.Usage)
	}
	f.StringVar(&db, "db", "", "the store, a store's .beads directory")
	return cmd
}

// actsTable is the acts as a table built from their definitions: each act's
// name, the flags it takes, when to record it and what a yes to it does.
func actsTable() string {
	widths := []int{7, 26, 20, 20}
	rows := [][][]string{{{"ACT"}, {"FLAGS"}, {"RECORD IT WHEN"}, {"A YES"}}}
	for _, a := range recommendation.Acts() {
		flags := a.Flags
		if len(flags) == 0 {
			flags = []string{"none"}
		}
		var flagLines []string
		for _, fl := range flags {
			flagLines = append(flagLines, wrapText(fl, widths[1])...)
		}
		rows = append(rows, [][]string{{a.Name}, flagLines, wrapText(a.When, widths[2]), wrapText(a.Yes, widths[3])})
	}
	var b strings.Builder
	b.WriteString("The acts --act names, as their definitions give them:\n\n")
	for i, row := range rows {
		if i > 1 {
			b.WriteString("\n")
		}
		height := 0
		for _, cell := range row {
			height = max(height, len(cell))
		}
		for line := 0; line < height; line++ {
			var cells []string
			for c, cell := range row {
				text := ""
				if line < len(cell) {
					text = cell[line]
				}
				if c < len(row)-1 {
					text = fmt.Sprintf("%-*s", widths[c], text)
				}
				cells = append(cells, text)
			}
			b.WriteString(strings.TrimRight("  "+strings.Join(cells, "  "), " ") + "\n")
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

// wrapText is text in lines of at most width characters, broken between
// words, and a word longer than width alone on its line.
func wrapText(text string, width int) []string {
	var out []string
	line := ""
	for _, w := range strings.Fields(text) {
		switch {
		case line == "":
			line = w
		case len(line)+1+len(w) <= width:
			line += " " + w
		default:
			out = append(out, line)
			line = w
		}
	}
	if line != "" {
		out = append(out, line)
	}
	return out
}

const beadAcceptLong = `Answers the question <bead>'s recommendation names with the operator's yes,
and makes the act the recommendation names, once. The board's Accept runs it
naming the question its row showed, and a sitting's sign-off runs it naming
the question its ruling answers, with --conversation naming the sitting's own
conversation, which it then does not warn of as a live sitting on the bead,
and a --var for each var the ruling settled, which takes the place of a
start's var of that key. gctk bead recommend --help gives the acts.

It takes the recommendation while its question is an open human gate that
holds <bead> and no other open bead, and, for an act that carries <bead> on,
such as a start, while nothing but that question holds <bead>, as gctk bead
holds reads it, and no route or arm is on it. A close is taken while <bead>
still passes the checks it was recorded under and still reads as its digest
recorded it, unless --conversation names an open conversation that tracks
<bead> or replies to the question, whose sitting's operator gave the yes
having read <bead>, and then while the disposition writer's own check passes
(bead-rehome.sh --check), which runs from the pack's scripts directory
GCTK_SCRIPTS_DIR names. A wait onto an open conversation that tracks <bead>,
which holds the merge of the pull request <bead> anchors, holds nothing here.
It runs under the bead's acceptance lock, from its live read to its last
write, and refuses while another Accept holds it. It records the acceptance on
the question (its token and the act as accepted), answers it "ruled: accepted:
<sentence> accept:<token>", and reads which answer the question took: bd's
resolve exits 0 on a gate already closed, so that read tells this answer from
one that reached it first, and the first stands. Then it makes the act. An
answer is the whole act, and the work the question held goes on by its own
wait. A start reads again that nothing but the question holds <bead>, slings
the formula titled "<formula> accept:<token>" with its vars, lifts <bead>'s
hold:mayor, since an Accept is a placement, and clears the recommendation
last. A close reads the same again, closes <bead> through the disposition
writer, held to the status and assignee its live read found and waiting for
the store's record lock 30 seconds at most, then lifts the hold and clears the
recommendation. Something else holding <bead> by then, a sling that poured
nothing, or a close the writer refused, opens the question again. A run that
stopped after its answer leaves an unfinished acceptance, which the next
Accept finishes under the same token, with the act the question records for
it: a start slings only when no root carries the token, slings the vars the
acceptance recorded, and refuses a --var that differs from them, and a close
on a closed <bead> only lifts the hold and clears the recommendation.

--dry-run prints what Accept would do now as one JSON object, and writes
nothing: the recommendation, where its question stands, what else holds
<bead>, its route or arm, what a yes does (after_yes), whether the yes carries
<bead> on (carries_on), and whether Accept takes it and why not, by the same
live read Accept makes, the writer's check of a close included. --answering
names a question the caller answers before it runs Accept, which the dry run
does not count as holding <bead>, and --conversation names the sitting's
conversation as Accept takes it.

<bead> may name a question, which names the one bead waiting on it. Accept,
and its dry run, then take that bead's recommendation only while it answers
that question, since a yes to one question is no yes to another. An answered
question that no open bead waits on names the closed bead whose recommendation
still names it, so the Accept a stopped Accept names finishes an acceptance
whose close landed before its clear. <bead> may name a conversation, which
names the bead it tracks. A closed bead names itself, since a yes to its
question is no yes to the bead that carries its work now. A pull request's
number or URL names the anchor gc-helm.sh resolve names, which needs
GCTK_SCRIPTS_DIR. --db names the store, a store's .beads directory. Without it
the store is the one gc routes the bead to.

exit: 0 accepted, or an acceptance an earlier Accept left was finished; with
        --dry-run, the answer was read
      1 the sling poured nothing, and the question is open again
      2 usage, or the bead carries no recommendation
      3 the acceptance lock could not be taken
      4 refused, or a step did not land: the message says what did and what runs it again`

// closeLockWait bounds how long Accept's disposition writer waits for the
// store's record lock (PR_RECORD_LOCK_WAIT_SECS in bead-rehome.sh). A run of
// the landing order holds the lock one act at a time, each stopped at actStop,
// so the close waits out one act, and the board's call on Accept, which
// DefaultTimeout bounds in services/helm/internal/verbs/actuate.go, keeps the
// rest of its time for Accept's other calls. A longer hold refuses the close,
// and the question opens again for the operator's next yes.
var closeLockWait = fmt.Sprintf("PR_RECORD_LOCK_WAIT_SECS=%d", int(actStop/time.Second))

func newBeadAcceptCmd(stdout, stderr io.Writer) *cobra.Command {
	var req recommendation.AcceptRequest
	var db string
	var dryRun bool
	var answering []string
	cmd := &cobra.Command{
		Use:   "accept <bead> [--reason <text>] [--conversation <task>] [--var <key>=<value>]... [--dry-run [--answering <question>]...] [--db <path>]",
		Short: "answer a question with the operator's yes to its bead's recommendation, and make its act, once",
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
			rt := gascity.New().With(closeLockWait)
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
				return acceptDryRun(r, subject, question, req.Conversation, answering, stdout, stderr, prog)
			}
			req.Bead, req.Question = subject, question
			out, err := r.Accept(req)
			if err != nil {
				return refusedExit(err, stderr, prog)
			}
			rec := out.Recommendation
			if out.Root != "" {
				fmt.Fprintf(stdout, "%s: acceptance %s on %s had already landed (root %s), so it finished the acceptance and started nothing more. After the yes: %s\n", prog, out.Token, subject, out.Root, out.AfterYes)
				return nil
			}
			fmt.Fprintf(stdout, "%s: answered %s with the operator's yes to %s's recommendation (acceptance %s): %s. After the yes: %s\n", prog, rec.Question, subject, out.Token, rec.Sentence, out.AfterYes)
			return nil
		},
	}
	f := cmd.Flags()
	f.StringVar(&req.Reason, "reason", "", "why the recommendation is taken, which the note on the bead carries")
	f.StringVar(&req.Conversation, "conversation", "", "the conversation whose sitting's sign-off runs this Accept")
	f.StringArrayVar(&req.Vars, "var", nil, "a var a start's sling carries, <key>=<value>, repeatable")
	f.BoolVar(&dryRun, "dry-run", false, "print what Accept would do now as one JSON object, and write nothing")
	f.StringArrayVar(&answering, "answering", nil, "with --dry-run, a question the caller answers before it runs Accept, repeatable")
	f.StringVar(&db, "db", "", "the store, a store's .beads directory")
	return cmd
}

// acceptDryRun prints the offer Accept's live read finds for subject, to a
// call that named question or, when it is empty, the bead, and the sitting of
// conversation, as one JSON object.
func acceptDryRun(r *recommendation.Recommendations, subject, question, conversation string, answering []string, stdout, stderr io.Writer, prog string) error {
	o, err := r.Offer(subject, question, conversation, answering...)
	if err != nil {
		fmt.Fprintf(stderr, "%s: could not read %s's recommendation (%v)\n", prog, subject, err)
		return exit(4)
	}
	raw, err := json.Marshal(o)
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
