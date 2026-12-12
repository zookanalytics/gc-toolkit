package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/zookanalytics/gc-toolkit/services/gctk/conversation"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/claudecode"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/codex"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/feedback"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

func newConversationCmd(stdout, stderr io.Writer) *cobra.Command {
	return group("conversation", "a converse sitting's conversation with the operator",
		`The verbs a converse sitting runs in its conversation with the operator.`,
		newConversationStandInCmd(stdout, stderr))
}

const conversationStandInLong = `Reads a message a converse sitting is about to post to the operator the way
the operator would, and prints the reader's report: what it can say back, the
names it could not pin down, what told it nothing new, what it would cut, the
claims it doubts and the reply it expects. The reader is one clean model turn
on the provider the sitting runs, GC_PROVIDER, with the model the questions
file names for that provider, and it sees nothing but the operator's turns and
the message. The report finds where the operator may stumble. It is no verdict.

Standard input holds one block for each turn the operator typed in the
conversation, verbatim and oldest first, between a line <turn> and a line
</turn>, then the whole message between a line <message> and a line
</message>. When it holds no turn, the reader sees the conversation's
description, the request that opened it, read from the store gc routes the
conversation to. The questions file is agents/_converse/stand-in.md in the pack
whose scripts directory GCTK_SCRIPTS_DIR names, or gc names when it is unset.

The read has a limit. A read that fails or runs past the limit prints no report,
and the message is posted as it was written.

exit: 0 the report printed, with the model, the time and the tokens on stderr
      1 no read: the call failed or ran past its limit, or no reader, model or
        questions file was found
      2 usage`

func newConversationStandInCmd(stdout, stderr io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "stand-in <conversation>",
		Short: "read a message the way the operator would, before the sitting posts it",
		Long:  conversationStandInLong,
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			raw, err := io.ReadAll(os.Stdin)
			if err != nil {
				fmt.Fprintf(stderr, "gctk conversation stand-in: standard input did not read: %v\n", err)
				return exit(2)
			}
			d, err := conversation.ParseDraft(string(raw))
			if err != nil {
				fmt.Fprintf(stderr, "gctk conversation stand-in: %v\n", err)
				return exit(2)
			}
			s := conversation.StandIn{
				Provider: os.Getenv("GC_PROVIDER"),
				Readers:  map[string]conversation.Reader{"claude": claudecode.New(), "codex": codex.New()},
				OpeningAsk: func(ctx context.Context) (string, error) {
					return openingAsk(ctx, args[0])
				},
			}
			return exit(standIn(s, d, stdout, stderr))
		},
	}
}

// standIn runs s on d with the pack's questions file and prints what came back.
func standIn(s conversation.StandIn, d conversation.Draft, stdout, stderr io.Writer) int {
	q, err := standInQuestions()
	if err == nil {
		s.Questions = q
		var r conversation.Report
		if r, err = s.Read(context.Background(), d); err == nil {
			fmt.Fprintln(stdout, r.Text)
			fmt.Fprintf(stderr, "gctk conversation stand-in: read by %s on %s in %s, %d tokens\n",
				r.Model, r.Provider, r.Elapsed.Round(100*time.Millisecond), r.Tokens)
			return 0
		}
	}
	fmt.Fprintf(stderr, "gctk conversation stand-in: no read: %v; post the message as you wrote it\n", err)
	return 1
}

// standInQuestions is the pack's questions file, beside its scripts directory.
func standInQuestions() (string, error) {
	scripts, err := feedback.ScriptsDir()
	if err != nil {
		return "", err
	}
	raw, err := os.ReadFile(filepath.Join(scripts, "..", "..", "agents", "_converse", "stand-in.md"))
	if err != nil {
		return "", fmt.Errorf("the questions file did not read: %w", err)
	}
	return string(raw), nil
}

// openingAsk is the description of the conversation, from the store gc routes
// it to.
func openingAsk(ctx context.Context, conv string) (string, error) {
	l, err := ledger.OpenContext(ctx, "", conv)
	if err != nil {
		return "", err
	}
	snap, err := l.Read(conv)
	if err != nil {
		return "", err
	}
	rec, ok := snap.Record(conv)
	if !ok {
		return "", fmt.Errorf("%s is not in the store", conv)
	}
	return rec.Description(), nil
}
