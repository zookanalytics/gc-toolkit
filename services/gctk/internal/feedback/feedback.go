// Package feedback is gctk's seam to the pack's one definition of feedback,
// the shell rule `pr-post.sh feedback-def` prints (docs/gctk-architecture.md,
// "The adapters"). Every reader of feedback applies that definition, the
// intake among them, so no reader carries the rule of its own: this adapter
// runs it through jq, as each shell reader does, and holds none of it. It
// answers which posts are feedback (gc_feedback) that the city has not taken,
// since they carry neither of its marks (gc_city_taken and gc_city_handled),
// among the inline comments a dismissal has not retired (live_comments), and
// which review threads wait on the city's answer (gc_thread_awaits_answer).
// Each post reaches the definition with the type of its author's account, which
// tells an app's post, and an inline comment with whether its review's author
// can push to the repository.
//
// The definition is loaded once, from the pack's scripts directory, in the
// rig's checkout, whose default branch declares the posts that are not for
// review. A read that does not run returns an error, never an answer, because
// a post wrongly read as no feedback lets a PR merge over it.
package feedback

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Rule is the definition, loaded.
type Rule struct {
	def string
}

// Review is a review, in the facts the definition weighs one by. AuthorType is
// the type GitHub gives its author's account, such as User or Bot, and
// AuthorCanPush whether that author can push to the repository, which the
// definition weighs on the review that carries an inline comment. Reactions
// are the reactions the account the city posts as left on it.
type Review struct {
	ID            int64
	Author        string
	AuthorType    string
	AuthorCanPush bool
	Body          string
	State         string
	SubmittedAt   string
	Reactions     []string
}

// Comment is an inline comment or a conversation comment. AuthorType is a
// review's. Review is the review that carried an inline comment, nil for a
// conversation comment, and Reactions are the reactions the account the city
// posts as left on it.
type Comment struct {
	ID         int64
	Author     string
	AuthorType string
	Body       string
	CreatedAt  string
	Review     *Review
	Reactions  []string
}

// Thread is a review thread with its comments, oldest first.
type Thread struct {
	ID       string
	Resolved bool
	Comments []Comment
}

// ScriptsDir is the pack's scripts directory: GCTK_SCRIPTS_DIR when it is set,
// which gctk-resolve.sh exports, and otherwise the one `gc gc-toolkit
// scripts-dir` prints.
func ScriptsDir() (string, error) {
	if dir := os.Getenv("GCTK_SCRIPTS_DIR"); dir != "" {
		return dir, nil
	}
	cmd := exec.Command("gc", "gc-toolkit", "scripts-dir")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if dir := strings.TrimSpace(string(out)); err == nil && dir != "" {
		return dir, nil
	}
	if msg := strings.TrimSpace(stderr.String()); msg != "" {
		return "", fmt.Errorf("feedback: the pack's scripts directory did not resolve: %s", msg)
	}
	return "", errors.New("feedback: the pack's scripts directory did not resolve: GCTK_SCRIPTS_DIR is unset and gc named none")
}

// Load reads the definition through pr-post.sh in scripts, run in checkout, a
// directory in the rig's checkout, so it holds the prefixes the rig declares.
func Load(scripts, checkout string) (*Rule, error) {
	cmd := exec.Command("bash", filepath.Join(scripts, "pr-post.sh"), "feedback-def")
	cmd.Dir = checkout
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	def := strings.TrimSpace(string(out))
	if err != nil || def == "" {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" && err != nil {
			msg = err.Error()
		}
		return nil, fmt.Errorf("feedback: pr-post.sh feedback-def printed no definition: %s", msg)
	}
	return &Rule{def: def}, nil
}

// Untaken is the posts that are feedback and that the city has not taken, by
// their ids in each id space: the reviews, the inline comments and the
// conversation comments.
type Untaken struct {
	Reviews, Inline, Conversation []int64
}

// Untaken returns the posts among reviews, inline and conversation, a PR's
// reviews, inline comments and conversation comments, that are feedback and
// carry neither of the city's marks, in one application of the definition. An
// inline comment a dismissal retired is no feedback, and each inline comment is
// dated by the review that carried it.
func (r *Rule) Untaken(self, since string, reviews []Review, inline, conversation []Comment) (Untaken, error) {
	revRows := make([]map[string]any, 0, len(reviews))
	for _, v := range reviews {
		revRows = append(revRows, map[string]any{"id": v.ID, "user": user(v.Author, v.AuthorType), "body": v.Body,
			"state": v.State, "submitted_at": nullable(v.SubmittedAt), "reactionGroups": groups(v.Reactions)})
	}
	carriers := []map[string]any{}
	seen := map[int64]bool{}
	inlineRows := make([]map[string]any, 0, len(inline))
	for _, c := range inline {
		row := map[string]any{"id": c.ID, "user": user(c.Author, c.AuthorType), "body": c.Body, "created_at": nullable(c.CreatedAt),
			"reactionGroups": groups(c.Reactions)}
		if c.Review != nil {
			row["pull_request_review_id"] = c.Review.ID
			if !seen[c.Review.ID] {
				seen[c.Review.ID] = true
				carriers = append(carriers, map[string]any{"id": c.Review.ID, "state": c.Review.State,
					"submitted_at": nullable(c.Review.SubmittedAt)})
			}
		}
		inlineRows = append(inlineRows, row)
	}
	convoRows := make([]map[string]any, 0, len(conversation))
	for _, c := range conversation {
		convoRows = append(convoRows, map[string]any{"id": c.ID, "user": user(c.Author, c.AuthorType), "body": c.Body,
			"created_at": nullable(c.CreatedAt), "reactionGroups": groups(c.Reactions)})
	}
	out, err := r.run(self, since, `def gc_untaken: select(gc_feedback($self; $since)
    and ((gc_city_taken or gc_city_handled) | not)) | .id;
  (input) as $reviews | (input) as $revs | (input) as $inline | (input) as $convo
  | { reviews: [ $reviews[] | gc_untaken ], inline: [ $inline | live_comments($revs)[] | gc_untaken ],
      conversation: [ $convo[] | gc_untaken ] }`, revRows, carriers, inlineRows, convoRows)
	if err != nil {
		return Untaken{}, err
	}
	var got struct {
		Reviews      []int64 `json:"reviews"`
		Inline       []int64 `json:"inline"`
		Conversation []int64 `json:"conversation"`
	}
	if err := json.Unmarshal(out, &got); err != nil {
		return Untaken{}, fmt.Errorf("feedback: the untaken posts did not decode: %w", err)
	}
	return Untaken{Reviews: got.Reviews, Inline: got.Inline, Conversation: got.Conversation}, nil
}

// groups is reactions, the ones the account the city posts as left on a post,
// as the reactionGroups a GraphQL read gives, which the city's marks read.
func groups(reactions []string) []map[string]any {
	out := []map[string]any{}
	for _, x := range reactions {
		out = append(out, map[string]any{"content": x, "viewerHasReacted": true})
	}
	return out
}

// Awaiting returns the ids of the review threads that wait on the city's
// answer.
func (r *Rule) Awaiting(self, since string, threads []Thread) ([]string, error) {
	nodes := make([]map[string]any, 0, len(threads))
	for _, t := range threads {
		posts := make([]map[string]any, 0, len(t.Comments))
		for _, c := range t.Comments {
			post := map[string]any{"author": author(c.Author, c.AuthorType), "body": c.Body,
				"createdAt": nullable(c.CreatedAt), "pullRequestReview": nil, "reactionGroups": groups(c.Reactions)}
			if c.Review != nil {
				post["pullRequestReview"] = map[string]any{"state": c.Review.State,
					"submittedAt": nullable(c.Review.SubmittedAt), "authorCanPushToRepository": c.Review.AuthorCanPush}
			}
			posts = append(posts, post)
		}
		nodes = append(nodes, map[string]any{"id": t.ID, "isResolved": t.Resolved,
			"comments": map[string]any{"nodes": posts}})
	}
	out, err := r.run(self, since, `[ .[] | select(gc_thread_awaits_answer($self; $since)) | .id ]`, nodes)
	if err != nil {
		return nil, err
	}
	var ids []string
	if err := json.Unmarshal(out, &ids); err != nil {
		return nil, fmt.Errorf("feedback: the threads' answer did not decode: %w", err)
	}
	return ids, nil
}

// run applies the definition and program to inputs through jq, each input one
// JSON document on its standard input. A program over more than one input
// reads them with `input`, so jq starts with no input of its own.
func (r *Rule) run(self, since, program string, inputs ...any) ([]byte, error) {
	var in bytes.Buffer
	enc := json.NewEncoder(&in)
	for _, v := range inputs {
		if err := enc.Encode(v); err != nil {
			return nil, fmt.Errorf("feedback: an input did not encode: %w", err)
		}
	}
	args := []string{"-c", "--arg", "self", self, "--arg", "since", since}
	if len(inputs) > 1 {
		args = append(args, "-n")
	}
	args = append(args, r.def+"\n"+program)
	cmd := exec.Command("jq", args...)
	cmd.Stdin = &in
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return nil, fmt.Errorf("feedback: jq: %s", msg)
		}
		return nil, fmt.Errorf("feedback: jq: %w", err)
	}
	return out, nil
}

// user is an author as a REST row names one, with the type of its account,
// and author as a GraphQL node does, each null when GitHub names none.
func user(name, typ string) any {
	if name == "" {
		return nil
	}
	return map[string]string{"login": name, "type": typ}
}

func author(name, typ string) any {
	if name == "" {
		return nil
	}
	return map[string]string{"login": name, "__typename": typ}
}

// nullable is an instant GitHub left unset as null, which the definition
// passes over for the next instant it dates a post by.
func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}
