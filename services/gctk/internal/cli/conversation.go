package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/zookanalytics/gc-toolkit/services/gctk/handback"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

// `gctk conversation handback` is how a converse sitting records each
// hand-back on its conversation, and how a script that shows a conversation
// asks what it recorded. The handback domain owns the keys and holds the rule;
// this command reads the text and prints the answer.

func newConversationCmd(stdout, stderr io.Writer) *cobra.Command {
	return group("conversation", "a converse sitting's conversation with the operator",
		"A conversation is the task a converse sitting holds with the operator about one subject "+
			"(docs/human-engagement.md). Its sitting records each hand-back it posts on it.",
		newConversationHandbackCmd(stdout, stderr))
}

const conversationHandbackLong = `Records a converse sitting's hand-back on its conversation, or prints what each
conversation named records.

With --file, the file's text is the hand-back, as the sitting posts it. - reads
it from stdin, and the text ends at its last line, as a shell's $(cat) reads it.
It replaces the hand-back recorded before, stamped with the time it is recorded,
in one write whose exit decides whether it landed. Once the conversation reads
closed, the hand-back is its visit's conclusion, so the comment that shows the
visit on its subject's PR is drawn again (pr-sitting-comment.sh refresh
--sitting), which never fails the record.

--stay says the hand-back is the one the sitting's stay begins with, which only
the sitting knows: the stay's call dates nothing it writes on a second stay that
keeps its gate. The record then also marks the open gctk:needs-review gate the
conversation waits on, with the hand-back's time. While the stay waits on that
gate, a later hand-back makes the conversation the operator's move.

It refuses, writing nothing: a hand-back with no words, a bead that is no
conversation, and with --stay, a conversation that waits on no open
gctk:needs-review gate, or on more than one. Record a stay's hand-back once the
stay's call has stayed.

With no --file, it prints one JSON line for each conversation named, in the
order named: {"conversation", "text", "at"}, the hand-back it records whole and
when it was recorded, both empty when it records none.

--db names the conversations' store, a store's .beads directory. Without it the
call works in the store gc routes the first conversation to.

exit: 0 recorded, or printed
      2 usage, or the record was refused, and it says why
      4 a read or the write did not land, and it says which`

func newConversationHandbackCmd(stdout, stderr io.Writer) *cobra.Command {
	var file, db string
	var stay bool
	cmd := &cobra.Command{
		Use:   "handback <conversation>... [--file -|<path> [--stay]] [--db <path>]",
		Short: "record a sitting's hand-back on its conversation, or print what each conversation records",
		Long:  conversationHandbackLong,
		Args:  cobra.MinimumNArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			const prog = "gctk conversation handback"
			ids := make([]string, len(args))
			for i, a := range args {
				if ids[i] = strings.TrimSpace(a); ids[i] == "" {
					fmt.Fprintf(stderr, "%s: a conversation named is empty. Nothing was recorded\n", prog)
					return exit(2)
				}
			}
			if !c.Flags().Changed("file") {
				if stay {
					fmt.Fprintf(stderr, "%s: --stay marks the hand-back --file records, so it needs --file. Nothing was recorded\n", prog)
					return exit(2)
				}
				return exit(conversationHandbackPrint(prog, ids, db, stdout, stderr))
			}
			if len(ids) > 1 {
				fmt.Fprintf(stderr, "%s: a hand-back is recorded on one conversation, and %d were named. Nothing was recorded\n", prog, len(ids))
				return exit(2)
			}
			return exit(conversationHandbackRecord(prog, ids[0], file, db, stay, stdout, stderr))
		},
	}
	f := cmd.Flags()
	f.StringVar(&file, "file", "", "the hand-back to record, - for stdin")
	f.BoolVar(&stay, "stay", false, "with --file: the hand-back is the one the sitting's stay begins with")
	f.StringVar(&db, "db", "", "the conversations' store, a store's .beads directory")
	return cmd
}

// conversationHandbackRecord records the hand-back the file holds on conv.
func conversationHandbackRecord(prog, conv, file, db string, stay bool, stdout, stderr io.Writer) int {
	var raw []byte
	var err error
	switch file {
	case "":
		fmt.Fprintf(stderr, "%s: --file names the hand-back's file, - for stdin. Nothing was recorded\n", prog)
		return 2
	case "-":
		raw, err = io.ReadAll(os.Stdin)
	default:
		raw, err = os.ReadFile(file)
	}
	if err != nil {
		fmt.Fprintf(stderr, "%s: the hand-back did not read (%v). Nothing was recorded\n", prog, err)
		return 4
	}
	l, err := ledger.Open(db, conv)
	if err != nil {
		fmt.Fprintf(stderr, "%s: could not open %s's store (%v). Nothing was recorded\n", prog, conv, err)
		return 4
	}
	r := &handback.Recorder{Ledger: l, City: gascity.New(), Now: time.Now}
	done, err := r.Record(handback.Request{Conversation: conv, Text: strings.TrimRight(string(raw), "\n"), Stay: stay})
	switch {
	case handback.Refused(err):
		fmt.Fprintf(stderr, "%s: %v. Nothing was recorded\n", prog, err)
		return 2
	case err != nil:
		fmt.Fprintf(stderr, "%s: %v, so its tab would print an older hand-back, or none. Re-run it\n", prog, err)
		return 4
	}
	line := fmt.Sprintf("%s: recorded on %s at %s", prog, conv, done.At)
	if done.Gate != "" {
		line += ", as the hand-back its stay on " + done.Gate + " began with"
	}
	fmt.Fprintln(stdout, line)
	if done.Closed && done.Redraw != "" {
		fmt.Fprintf(stderr, "%s: %s has closed, and the comment that shows its visit on the PR was not drawn again: %s\n", prog, conv, done.Redraw)
	}
	return 0
}

// handbackLine is one conversation's hand-back as the read prints it.
type handbackLine struct {
	Conversation string `json:"conversation"`
	Text         string `json:"text"`
	At           string `json:"at"`
}

// conversationHandbackPrint prints the hand-back each conversation records, one
// JSON line each, in the order named.
func conversationHandbackPrint(prog string, ids []string, db string, stdout, stderr io.Writer) int {
	l, err := ledger.Open(db, ids[0])
	if err != nil {
		fmt.Fprintf(stderr, "%s: could not open %s's store (%v)\n", prog, ids[0], err)
		return 4
	}
	got, err := handback.Read(l, ids...)
	if err != nil {
		fmt.Fprintf(stderr, "%s: %v\n", prog, err)
		return 4
	}
	enc := json.NewEncoder(stdout)
	enc.SetEscapeHTML(false)
	for _, id := range ids {
		h := got[id]
		if err := enc.Encode(handbackLine{Conversation: id, Text: h.Text, At: h.At}); err != nil {
			fmt.Fprintf(stderr, "%s: %v\n", prog, err)
			return 4
		}
	}
	return 0
}
