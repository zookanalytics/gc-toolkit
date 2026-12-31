package cli

import (
	"encoding/json"
	"io"
	"os"

	"github.com/spf13/cobra"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/git"
	"github.com/zookanalytics/gc-toolkit/services/gctk/session"
)

// sessionDocsReminderLong is docs-reminder's help.
const sessionDocsReminderLong = `Reads the payload of a PostToolUse hook on stdin, the one Claude Code sends
after a tool call, and prints the docs reminder as the hook's context when a
polecat has just saved a Markdown file that a commit can take:

  {"hookSpecificOutput":{"hookEventName":"PostToolUse","additionalContext":"<the reminder>"}}

The reminder asks the agent to check the prose it wrote against the polecats'
standard on prose that names code, before it commits (session.DocsReminder
holds its text). A save is a Write or an Edit of a file whose name ends in .md.
A commit can take a file in a worktree that git does not ignore there. So a
draft in a temporary directory, a memory note, and any other file outside a
worktree print nothing. So does a session whose GC_TEMPLATE names a class
other than the polecat, such as a person's own session started in a polecat's
home.

exit: 0 whatever the payload holds, since a hook that cannot read its payload
        must never stop the agent's turn
      2 usage`

// hookFileCall is the part of a PostToolUse payload the docs reminder reads,
// which Claude Code sends for a Write and an Edit alike.
type hookFileCall struct {
	ToolName  string `json:"tool_name"`
	ToolInput struct {
		FilePath string `json:"file_path"`
	} `json:"tool_input"`
}

// postToolUseContext is a PostToolUse hook's object that adds context, which
// Claude Code gives the agent beside the tool's result.
type postToolUseContext struct {
	HookSpecificOutput struct {
		HookEventName     string `json:"hookEventName"`
		AdditionalContext string `json:"additionalContext"`
	} `json:"hookSpecificOutput"`
}

func newSessionDocsReminderCmd(stdout io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "docs-reminder",
		Short: "remind a polecat that has just saved docs prose to name the code it describes instead of retelling it",
		Long:  sessionDocsReminderLong,
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			raw, err := io.ReadAll(os.Stdin)
			if err == nil {
				docsReminder(raw, os.Getenv("GC_TEMPLATE"), git.Committable, stdout)
			}
			return nil
		},
	}
}

// docsReminder prints the reminder as a PostToolUse hook's context for a
// polecat's save of a Markdown file committable says a commit can take, and
// nothing for any other payload.
func docsReminder(raw []byte, template string, committable func(path string) (bool, error), stdout io.Writer) {
	var call hookFileCall
	if !session.Polecat(template) || json.Unmarshal(raw, &call) != nil ||
		!session.SavesDocs(call.ToolName, call.ToolInput.FilePath) {
		return
	}
	if ok, err := committable(call.ToolInput.FilePath); err != nil || !ok {
		return
	}
	var out postToolUseContext
	out.HookSpecificOutput.HookEventName = "PostToolUse"
	out.HookSpecificOutput.AdditionalContext = session.DocsReminder()
	enc := json.NewEncoder(stdout)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(out)
}
