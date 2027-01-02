package cli

import (
	"encoding/json"
	"io"
	"os"
	"slices"
	"time"

	"github.com/spf13/cobra"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/claudecode"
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
holds its text). A save is a Write or an Edit of a file whose name ends in .md,
or a Bash command that changed such a file after the call started, by the start
Claude Code records in the session's transcript (claudecode.CallStarted). The
verb looks for that file among the paths session.NamedDocs reads in the
command. A command that only reads a file it changed earlier saves nothing.
Claude Code runs the hook only after a call that succeeds, so a command that
saves a page and then fails reminds of nothing. Nor does a Bash save by a path
that NamedDocs, as its doc says, skips or reads wrong, or one made once a
release of Claude Code stops writing that start to the transcript. The PR's
review reads such a page as it reads any other. A commit can take a file in a
worktree that git does not ignore there. So a draft in a temporary directory, a
memory note, and any other file outside a worktree print nothing. So does a
session whose GC_TEMPLATE names a class other than the polecat, such as a
person's own session started in a polecat's home.

exit: 0 whatever the payload holds, since a hook that cannot read its payload
        must never stop the agent's turn
      2 usage`

// hookToolCall is the part of a PostToolUse payload the docs reminder reads:
// the saved file of a Write or an Edit, and a Bash call's command, with what
// it is read against.
type hookToolCall struct {
	ToolName  string `json:"tool_name"`
	ToolInput struct {
		FilePath string `json:"file_path"`
		Command  string `json:"command"`
	} `json:"tool_input"`
	Cwd            string `json:"cwd"`
	TranscriptPath string `json:"transcript_path"`
	ToolUseID      string `json:"tool_use_id"`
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
				docsReminder(raw, os.Getenv("GC_TEMPLATE"), git.Committable, claudecode.CallStarted, stdout)
			}
			return nil
		},
	}
}

// docsReminder prints the reminder as a PostToolUse hook's context for a
// polecat's save of a Markdown file committable says a commit can take, and
// nothing for any other payload. started is when a call began, by its id in the
// session's transcript.
func docsReminder(raw []byte, template string, committable func(path string) (bool, error),
	started func(transcript, id string) (time.Time, bool), stdout io.Writer) {
	var call hookToolCall
	if !session.Polecat(template) || json.Unmarshal(raw, &call) != nil {
		return
	}
	var saved []string
	switch {
	case session.SavesDocs(call.ToolName, call.ToolInput.FilePath):
		saved = []string{call.ToolInput.FilePath}
	case call.ToolName == "Bash":
		named := session.NamedDocs(call.ToolInput.Command, call.Cwd)
		if len(named) == 0 {
			return
		}
		began, ok := started(call.TranscriptPath, call.ToolUseID)
		if !ok {
			return
		}
		for _, path := range named {
			if fi, err := os.Stat(path); err == nil && fi.Mode().IsRegular() && !fi.ModTime().Before(began) {
				saved = append(saved, path)
			}
		}
	}
	if !slices.ContainsFunc(saved, func(path string) bool {
		ok, err := committable(path)
		return err == nil && ok
	}) {
		return
	}
	var out postToolUseContext
	out.HookSpecificOutput.HookEventName = "PostToolUse"
	out.HookSpecificOutput.AdditionalContext = session.DocsReminder()
	enc := json.NewEncoder(stdout)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(out)
}
