package prstatus_test

import (
	"reflect"
	"testing"

	"github.com/zookanalytics/gc-toolkit/services/gctk/pr"
	"github.com/zookanalytics/gc-toolkit/services/gctk/pr/prstatus"
	"github.com/zookanalytics/gc-toolkit/services/gctk/review"
	"github.com/zookanalytics/gc-toolkit/services/gctk/session"
	"github.com/zookanalytics/gc-toolkit/services/gctk/standing/person"
)

// Render puts the evaluator's answer in the status vocabulary, by Derive's
// precedence: what a person must clear, then another open PR the PR waits on,
// then a person's post the city works or a failed check the city's work acts
// on, then an approved PR the city lands unless a conversation stays for work,
// then the city's work, a side of GitHub's the landing order has yet to read
// among it, then the approval alone.
func TestRenderTheEvaluatorsAnswer(t *testing.T) {
	cond := func(k pr.Kind, value string) pr.Condition { return pr.Condition{Kind: k, Value: value} }
	const post = "https://github.com/acme/widgets/pull/7#issuecomment-700"
	staying := prstatus.Facts{Staying: []person.Blocker{{ID: "tk-conv", Title: "a conversation that stays for its work"}}}
	waiting := prstatus.Facts{PRs: []person.Blocker{{ID: "tk-b", Title: "the PR that fixes main"}}}
	gated := prstatus.Facts{Gates: []person.Blocker{{ID: "gate", Title: "decide"}}}
	cases := []struct {
		name  string
		ready bool
		conds []pr.Condition
		facts prstatus.Facts
		want  prstatus.State
	}{
		{"a ready PR is merging", true, nil, prstatus.Facts{}, prstatus.Merging},
		{"an approved PR with a check still running is merging",
			false, []pr.Condition{cond(pr.KindCheckPending, "test")}, prstatus.Facts{}, prstatus.Merging},
		{"an approved PR the review loop has not passed is merging",
			false, []pr.Condition{cond(pr.KindReview, ""), cond(pr.KindInFlight, "")}, prstatus.Facts{}, prstatus.Merging},
		{"an unapproved PR with the city's work left is working",
			false, []pr.Condition{cond(pr.KindApproval, ""), cond(pr.KindDraft, "")}, prstatus.Facts{}, prstatus.Working},
		{"an unapproved PR with a post the city has not taken is working",
			false, []pr.Condition{cond(pr.KindApproval, ""), cond(pr.KindFeedback, post)}, prstatus.Facts{}, prstatus.Working},
		{"an approved PR with a post the city has not taken is working, ahead of merging",
			false, []pr.Condition{cond(pr.KindFeedback, post)}, prstatus.Facts{}, prstatus.Working},
		{"an approved PR whose open ask carries a person's post is working, ahead of merging",
			false, []pr.Condition{{Kind: pr.KindWait, ID: "tk-ask", Value: post}, cond(pr.KindReview, "")}, prstatus.Facts{},
			prstatus.Working},
		{"an approved PR waiting on an ask that carries no post is merging",
			false, []pr.Condition{{Kind: pr.KindWait, ID: "tk-fix"}, cond(pr.KindReview, "")}, prstatus.Facts{}, prstatus.Merging},
		{"a post the city has not taken beside a human gate needs attention",
			false, []pr.Condition{cond(pr.KindFeedback, post), {Kind: pr.KindWait, ID: "gate"}},
			prstatus.Facts{Gates: []person.Blocker{{ID: "gate", Title: "decide"}}}, prstatus.NeedsAttention},
		{"an unapproved PR whose review thread waits on the city's answer, with nothing acting on it, needs attention",
			false, []pr.Condition{cond(pr.KindApproval, ""), cond(pr.KindThread, "T1")}, prstatus.Facts{}, prstatus.NeedsAttention},
		{"a PR waiting only on an approval needs review",
			false, []pr.Condition{cond(pr.KindApproval, ""), cond(pr.KindMergeState, "BLOCKED")}, prstatus.Facts{}, prstatus.NeedsReview},
		{"a PR whose request for changes stands needs review",
			false, []pr.Condition{cond(pr.KindChangesRequested, "operator")}, prstatus.Facts{}, prstatus.NeedsReview},
		{"a hold set by hand needs attention",
			false, []pr.Condition{cond(pr.KindHold, "")}, prstatus.Facts{}, prstatus.NeedsAttention},
		{"a failed required check needs attention",
			false, []pr.Condition{cond(pr.KindCheckFailed, "test")}, prstatus.Facts{}, prstatus.NeedsAttention},
		{"a PR that is not the one the record names needs attention",
			false, []pr.Condition{cond(pr.KindRecord, "")}, prstatus.Facts{}, prstatus.NeedsAttention},
		{"a PR closed on the record needs attention",
			false, []pr.Condition{cond(pr.KindOpen, "")}, prstatus.Facts{}, prstatus.NeedsAttention},
		{"an approved PR GitHub blocks for a rule nothing else names needs attention",
			false, []pr.Condition{cond(pr.KindMergeState, "BLOCKED")}, prstatus.Facts{}, prstatus.NeedsAttention},
		{"an approved PR that conflicts with nothing else left needs attention",
			false, []pr.Condition{cond(pr.KindMergeState, "DIRTY")}, prstatus.Facts{}, prstatus.NeedsAttention},
		{"an approved PR GitHub has not computed yet is merging",
			false, []pr.Condition{cond(pr.KindMergeState, "UNKNOWN")}, prstatus.Facts{}, prstatus.Merging},
		{"an approved PR behind a base that requires it current, with nothing else left, needs attention",
			false, []pr.Condition{cond(pr.KindMergeState, "BEHIND")}, prstatus.Facts{}, prstatus.NeedsAttention},
		{"an approved PR in a merge state the evaluator does not merge on, with nothing else left, needs attention",
			false, []pr.Condition{cond(pr.KindMergeState, "HAS_HOOKS")}, prstatus.Facts{}, prstatus.NeedsAttention},
		{"a human gate the walk finds needs attention",
			false, []pr.Condition{cond(pr.KindWait, "")},
			prstatus.Facts{Gates: []person.Blocker{{ID: "gate", Title: "decide"}}}, prstatus.NeedsAttention},
		{"a review thread waiting on the city's answer, with nothing of the city's acting on it, needs attention",
			false, []pr.Condition{cond(pr.KindThread, "T1")}, prstatus.Facts{}, prstatus.NeedsAttention},
		{"one that work on the PR's branch acts on is the city's",
			false, []pr.Condition{cond(pr.KindThread, "T1"), {Kind: pr.KindWait, ID: "tk-fix"}}, prstatus.Facts{}, prstatus.Merging},
		{"one that a bead anchored to the PR acts on is the city's",
			false, []pr.Condition{cond(pr.KindApproval, ""), cond(pr.KindThread, "T1"), {Kind: pr.KindInFlight, ID: "tk-k"}},
			prstatus.Facts{}, prstatus.Working},
		{"one beside a post the city has not taken is the city's, and the PR is working",
			false, []pr.Condition{cond(pr.KindThread, "T1"), cond(pr.KindFeedback, post)}, prstatus.Facts{}, prstatus.Working},
		{"an approved PR a conversation whose sitting stays for work holds is working, as Derive reads it",
			false, []pr.Condition{{Kind: pr.KindWait, ID: "tk-conv"}}, staying, prstatus.Working},
		{"an unapproved PR a conversation whose sitting stays for work holds is working",
			false, []pr.Condition{cond(pr.KindApproval, ""), {Kind: pr.KindWait, ID: "tk-conv"}}, staying, prstatus.Working},
		{"a review thread beside a stay, with nothing of the city's acting on it, needs attention",
			false, []pr.Condition{cond(pr.KindThread, "T1"), {Kind: pr.KindWait, ID: "tk-conv"}}, staying, prstatus.NeedsAttention},
		{"a review thread beside a wait on another open PR, whose work acts on no thread of this PR's, needs attention",
			false, []pr.Condition{cond(pr.KindThread, "T1"), {Kind: pr.KindWait, ID: "tk-b"}}, waiting, prstatus.NeedsAttention},
		{"one that a bead anchored to the PR acts on, beside a wait on another open PR, waits on that PR",
			false, []pr.Condition{cond(pr.KindThread, "T1"), {Kind: pr.KindInFlight, ID: "tk-k"}, {Kind: pr.KindWait, ID: "tk-b"}},
			waiting, prstatus.WaitingOnPR},
		{"a PR whose GitHub side is unread is working, since no approval is known",
			false, []pr.Condition{cond(pr.KindGitHubUnread, "")}, prstatus.Facts{}, prstatus.Working},
		{"an unread PR beside the city's work is working",
			false, []pr.Condition{cond(pr.KindGitHubUnread, ""), {Kind: pr.KindInFlight, ID: "tk-k"}}, prstatus.Facts{},
			prstatus.Working},
		{"an unread PR a conversation whose sitting stays for work holds is working",
			false, []pr.Condition{cond(pr.KindGitHubUnread, ""), {Kind: pr.KindWait, ID: "tk-conv"}}, staying, prstatus.Working},
		{"an unread PR beside a human gate needs attention",
			false, []pr.Condition{cond(pr.KindGitHubUnread, ""), {Kind: pr.KindWait, ID: "gate"}},
			prstatus.Facts{Gates: []person.Blocker{{ID: "gate", Title: "decide"}}}, prstatus.NeedsAttention},
		{"an unread PR beside a bead a person owes needs attention",
			false, []pr.Condition{cond(pr.KindGitHubUnread, ""), {Kind: pr.KindWait, ID: "tk-owed"}},
			prstatus.Facts{Owed: []person.Blocker{{ID: "tk-owed", Title: "answer the question"}}}, prstatus.NeedsAttention},
		{"an unread PR a hold set by hand holds needs attention",
			false, []pr.Condition{cond(pr.KindGitHubUnread, ""), cond(pr.KindHold, "")}, prstatus.Facts{},
			prstatus.NeedsAttention},

		{"a failed required check the landing order's ask acts on is working",
			false, []pr.Condition{cond(pr.KindCheckFailed, "test"), cond(pr.KindApproval, ""), {Kind: pr.KindWait, ID: "tk-ask"}},
			prstatus.Facts{}, prstatus.Working},
		{"an approved PR whose failed check the city's work acts on is working, not merging",
			false, []pr.Condition{cond(pr.KindCheckFailed, "test"), {Kind: pr.KindWait, ID: "tk-ask"}}, prstatus.Facts{},
			prstatus.Working},
		{"a failed required check a rework on the branch acts on is working",
			false, []pr.Condition{cond(pr.KindCheckFailed, "test"), {Kind: pr.KindInFlight, ID: "tk-rw"}}, prstatus.Facts{},
			prstatus.Working},
		{"a failed required check the review run rules is working",
			false, []pr.Condition{cond(pr.KindCheckFailed, "test"), cond(pr.KindReview, ""), {Kind: pr.KindWait, ID: "tk-run"}},
			prstatus.Facts{}, prstatus.Working},
		{"a failed required check whose bring-current waits on another open PR waits on it",
			false, []pr.Condition{cond(pr.KindCheckFailed, "test"), {Kind: pr.KindWait, ID: "tk-bc"}}, waiting,
			prstatus.WaitingOnPR},
		{"a failed required check beside a human gate needs attention",
			false, []pr.Condition{cond(pr.KindCheckFailed, "test"), {Kind: pr.KindWait, ID: "gate"}}, gated,
			prstatus.NeedsAttention},
		{"a failed required check beside a stay, which acts on no check, needs attention",
			false, []pr.Condition{cond(pr.KindCheckFailed, "test"), {Kind: pr.KindWait, ID: "tk-conv"}}, staying,
			prstatus.NeedsAttention},
		{"a failed required check whose stay waits on another open PR waits on that PR",
			false, []pr.Condition{cond(pr.KindCheckFailed, "test"), {Kind: pr.KindWait, ID: "tk-conv"}},
			prstatus.Facts{Staying: staying.Staying, PRs: waiting.PRs}, prstatus.WaitingOnPR},
		{"an approved PR another open PR holds waits on it",
			false, []pr.Condition{{Kind: pr.KindWait, ID: "tk-rw"}}, waiting, prstatus.WaitingOnPR},
		{"an unapproved PR another open PR holds waits on it",
			false, []pr.Condition{cond(pr.KindApproval, ""), {Kind: pr.KindWait, ID: "tk-rw"}}, waiting, prstatus.WaitingOnPR},
		{"an unread PR another open PR holds waits on it",
			false, []pr.Condition{cond(pr.KindGitHubUnread, ""), {Kind: pr.KindWait, ID: "tk-rw"}}, waiting, prstatus.WaitingOnPR},
		{"a PR another open PR holds beside a post the city has not taken waits on it",
			false, []pr.Condition{cond(pr.KindFeedback, post), {Kind: pr.KindWait, ID: "tk-rw"}}, waiting, prstatus.WaitingOnPR},
		{"a hold set by hand beside another open PR needs attention",
			false, []pr.Condition{cond(pr.KindHold, ""), {Kind: pr.KindWait, ID: "tk-rw"}}, waiting, prstatus.NeedsAttention},
		{"a human gate beside another open PR needs attention",
			false, []pr.Condition{{Kind: pr.KindWait, ID: "gate"}, {Kind: pr.KindWait, ID: "tk-rw"}},
			prstatus.Facts{Gates: gated.Gates, PRs: waiting.PRs}, prstatus.NeedsAttention},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a := pr.Answer{Ready: c.ready, Conditions: c.conds}
			got := prstatus.Render(a, c.facts)
			if got != c.want {
				t.Fatalf("got %s, want %s", got, c.want)
			}
			if reasons := prstatus.RenderReasons(a, c.facts); (got == prstatus.NeedsAttention) != (len(reasons) > 0) {
				t.Fatalf("got %s with reasons %+v: needs-attention must hold exactly while a reason does", got, reasons)
			}
		})
	}
}

// Render reads needs-attention exactly while RenderReasons names something, so
// the state never names nothing. Every kind of condition the evaluator names,
// alone and beside each other kind, over each kind of fact the walk gathers,
// holds to it, as does each held value standing only beside needs-attention.
func TestNeedsAttentionAlwaysNamesWhatItNeeds(t *testing.T) {
	const at = "1111111111111111111111111111111111111111"
	kinds := []pr.Kind{pr.KindRecord, pr.KindGitHubUnread, pr.KindOpen, pr.KindDraft, pr.KindHead, pr.KindMergeState,
		pr.KindCheckFailed, pr.KindCheckPending, pr.KindApproval, pr.KindChangesRequested, pr.KindReview, pr.KindHold,
		pr.KindAssigned, pr.KindWait, pr.KindInFlight, pr.KindFeedback, pr.KindThread}
	values := map[pr.Kind][]string{pr.KindMergeState: {"BLOCKED", "DIRTY", "BEHIND", "UNKNOWN"}, pr.KindWait: {"", "post"}}
	condsOf := func(k pr.Kind) []pr.Condition {
		var out []pr.Condition
		for _, v := range append([]string{"x"}, values[k]...) {
			out = append(out, pr.Condition{Kind: k, ID: "tk-w", Value: v, Detail: string(k) + " " + v})
		}
		return out
	}
	blocker := []person.Blocker{{ID: "tk-w", Title: "the bead the PR waits on"}}
	facts := map[string]prstatus.Facts{
		"nothing":   {},
		"a gate":    {Gates: []person.Blocker{{ID: "tk-w", Title: "decide", IssueType: "gate", AwaitType: "human"}}},
		"owed":      {Owed: blocker},
		"staying":   {Staying: blocker},
		"a PR wait": {PRs: []person.Blocker{{ID: "tk-b", Title: "another PR"}}},
		"a run that ended": {Runs: []prstatus.Run{{ID: "tk-run", Status: "closed", Head: at, Target: "main",
			ClosedAt: "2026-11-29T00:00:00Z"}}},
		"a stuck prompt": {Prompts: []session.Prompt{{Session: "s-1", Bead: "tk-step", Words: "Session s-1 has waited 2h"}}},
	}
	check := func(t *testing.T, a pr.Answer, f prstatus.Facts) {
		t.Helper()
		state, reasons, held := prstatus.Render(a, f), prstatus.RenderReasons(a, f), prstatus.RenderHeld(a, f)
		if (state == prstatus.NeedsAttention) != (len(reasons) > 0) {
			t.Fatalf("conditions %+v over %+v rendered %s with reasons %+v", a.Conditions, f, state, reasons)
		}
		if len(held) > 0 && state != prstatus.NeedsAttention {
			t.Fatalf("conditions %+v over %+v held %v at %s", a.Conditions, f, held, state)
		}
	}
	for name, f := range facts {
		t.Run(name, func(t *testing.T) {
			check(t, pr.Answer{Ready: true, Head: at, Target: "main"}, f)
			for _, k := range kinds {
				for _, one := range condsOf(k) {
					check(t, pr.Answer{Head: at, Target: "main", Conditions: []pr.Condition{one}}, f)
					for _, k2 := range kinds {
						for _, two := range condsOf(k2) {
							check(t, pr.Answer{Head: at, Target: "main", Conditions: []pr.Condition{one, two}}, f)
						}
					}
				}
			}
		})
	}
}

// RenderReasons names what holds a PR on the pending record in the order the
// held: labels take: the gates the walk finds, the review threads waiting on
// the city's answer, then the beads a person owes. A wait on a gate, on a bead
// a person owes, on a conversation whose sitting stays for work or on another
// open PR is no work of the city's on the threads, so they still hold.
func TestRenderReasons(t *testing.T) {
	f := prstatus.Facts{
		Gates: []person.Blocker{{ID: "tk-gate", Title: "decide the scope"}},
		Owed:  []person.Blocker{{ID: "tk-owed", Title: "answer the question"}},
	}
	a := pr.Answer{Conditions: []pr.Condition{
		{Kind: pr.KindThread, Value: "T1"}, {Kind: pr.KindThread, Value: "T2"},
		{Kind: pr.KindWait, ID: "tk-gate"}, {Kind: pr.KindWait, ID: "tk-owed"},
	}}
	want := []prstatus.Reason{
		{Held: prstatus.HeldGate, ID: "tk-gate", Title: "decide the scope"},
		{Held: prstatus.HeldReview, Title: "2 review threads wait on the city's answer"},
		{Held: prstatus.HeldBlocked, ID: "tk-owed", Title: "answer the question"},
	}
	if got := prstatus.RenderReasons(a, f); !reflect.DeepEqual(got, want) {
		t.Fatalf("RenderReasons = %+v, want %+v", got, want)
	}
	wantHeld := []prstatus.Hold{prstatus.HeldGate, prstatus.HeldReview, prstatus.HeldBlocked}
	if got := prstatus.RenderHeld(a, f); !reflect.DeepEqual(got, wantHeld) {
		t.Fatalf("RenderHeld = %v, want %v", got, wantHeld)
	}
	t.Run("an unread side names no thread, so only what the walk finds holds the PR", func(t *testing.T) {
		unread := pr.Answer{Conditions: []pr.Condition{{Kind: pr.KindGitHubUnread}, {Kind: pr.KindWait, ID: "tk-gate"}}}
		want := []prstatus.Reason{{Held: prstatus.HeldGate, ID: "tk-gate", Title: "decide the scope"}}
		gated := prstatus.Facts{Gates: f.Gates}
		if got := prstatus.RenderReasons(unread, gated); !reflect.DeepEqual(got, want) {
			t.Fatalf("RenderReasons = %+v, want %+v", got, want)
		}
	})
	t.Run("a stay's wait acts on no thread, so the thread holds", func(t *testing.T) {
		stay := prstatus.Facts{Staying: []person.Blocker{{ID: "tk-conv", Title: "a conversation that stays for its work"}}}
		a := pr.Answer{Conditions: []pr.Condition{{Kind: pr.KindThread, Value: "T1"}, {Kind: pr.KindWait, ID: "tk-conv"}}}
		want := []prstatus.Reason{{Held: prstatus.HeldReview, Title: "1 review thread waits on the city's answer"}}
		if got := prstatus.RenderReasons(a, stay); !reflect.DeepEqual(got, want) {
			t.Fatalf("RenderReasons = %+v, want %+v", got, want)
		}
	})
	t.Run("a wait on another open PR acts on no thread, so the thread holds", func(t *testing.T) {
		waiting := prstatus.Facts{PRs: []person.Blocker{{ID: "tk-b", Title: "another PR"}}}
		a := pr.Answer{Conditions: []pr.Condition{{Kind: pr.KindThread, Value: "T1"}, {Kind: pr.KindWait, ID: "tk-b"}}}
		want := []prstatus.Reason{{Held: prstatus.HeldReview, Title: "1 review thread waits on the city's answer"}}
		if got := prstatus.RenderReasons(a, waiting); !reflect.DeepEqual(got, want) {
			t.Fatalf("RenderReasons = %+v, want %+v", got, want)
		}
	})
	t.Run("a fault of the PR's own that nothing of the city's moves is a blocker, named by what it is", func(t *testing.T) {
		const head = "1111111111111111111111111111111111111111"
		failed := pr.Condition{Kind: pr.KindCheckFailed, Value: "test",
			Detail: "required check test has a result at the head that did not pass (FAILURE)"}
		a := pr.Answer{Head: head, Target: "main", Conditions: []pr.Condition{
			{Kind: pr.KindHold, Detail: "a merge hold is set on the bead (true)"},
			{Kind: pr.KindRecord, Detail: "the PR on GitHub is not the one the record names: its base is dev, not main"},
			{Kind: pr.KindOpen, Detail: "the PR is closed"},
			{Kind: pr.KindMergeState, Value: "DIRTY", Detail: "GitHub reports the PR's merge state DIRTY, not CLEAN or UNSTABLE"},
			failed,
		}}
		want := []prstatus.Reason{
			{Held: prstatus.HeldBlocked, Title: "a merge hold is set on the bead (true)"},
			{Held: prstatus.HeldBlocked, Title: "the PR on GitHub is not the one the record names: its base is dev, not main"},
			{Held: prstatus.HeldBlocked, Title: "the PR is closed"},
			{Held: prstatus.HeldBlocked, Title: "GitHub reports the PR's merge state DIRTY, not CLEAN or UNSTABLE"},
			{Held: prstatus.HeldBlocked, Title: "required check test failed at head " + head + ", and nothing of the city's acts on it: " +
				failed.Detail},
		}
		if got := prstatus.RenderReasons(a, prstatus.Facts{}); !reflect.DeepEqual(got, want) {
			t.Fatalf("RenderReasons = %+v, want %+v", got, want)
		}
		blocked := pr.Answer{Head: head, Conditions: []pr.Condition{failed, {Kind: pr.KindMergeState, Value: "BLOCKED"}}}
		if got := prstatus.RenderReasons(blocked, prstatus.Facts{}); len(got) != 1 || got[0].Title != want[4].Title {
			t.Fatalf("a failed check beside the BLOCKED it explains gave %+v, want the check alone", got)
		}
		for _, other := range []pr.Condition{{Kind: pr.KindApproval}, {Kind: pr.KindWait, ID: "tk-fix"}, {Kind: pr.KindCheckPending}} {
			a := pr.Answer{Conditions: []pr.Condition{{Kind: pr.KindMergeState, Value: "DIRTY"}, other}}
			if got := prstatus.RenderReasons(a, prstatus.Facts{}); len(got) != 0 {
				t.Errorf("a merge state beside %s gave %+v, want none: it is left to the review or the city's work", other.Kind, got)
			}
		}
		acted := pr.Answer{Head: head, Conditions: []pr.Condition{failed, {Kind: pr.KindWait, ID: "tk-ask"}}}
		if got := prstatus.RenderReasons(acted, prstatus.Facts{}); len(got) != 0 {
			t.Fatalf("a failed check the city's ask acts on gave %+v, want none", got)
		}
		fix := []person.Blocker{{ID: "tk-b", Title: "the PR that fixes main"}}
		stay := []person.Blocker{{ID: "tk-conv", Title: "a conversation that stays for its work"}}
		for _, w := range []struct {
			name, wait string
			facts      prstatus.Facts
		}{
			{"a bring-current", "tk-bc", prstatus.Facts{PRs: fix}},
			{"a stay", "tk-conv", prstatus.Facts{Staying: stay, PRs: fix}},
		} {
			held := pr.Answer{Head: head, Conditions: []pr.Condition{failed, {Kind: pr.KindWait, ID: w.wait}}}
			if got := prstatus.RenderReasons(held, w.facts); len(got) != 0 {
				t.Errorf("a failed check whose wait on %s reaches another open PR gave %+v, want none: the PR waits on that PR", w.name, got)
			}
		}
	})
	t.Run("a thread the city's work acts on holds nothing", func(t *testing.T) {
		acted := pr.Answer{Conditions: []pr.Condition{{Kind: pr.KindThread, Value: "T1"}, {Kind: pr.KindWait, ID: "tk-fix"}}}
		if got := prstatus.RenderReasons(acted, prstatus.Facts{}); len(got) != 0 {
			t.Fatalf("RenderReasons = %+v, want none", got)
		}
	})
}

// RenderOwnAttention tells a PR on the pending record whose needs-attention
// rests on the human gates and the beads a person owes that hold it from one
// that reads needs-attention for a reason of its own as well. A wait of the
// bead's own on such a bead is answered with it, and a wait on anything else,
// such as work on the PR's branch, stays.
func TestRenderOwnAttention(t *testing.T) {
	const at = "1111111111111111111111111111111111111111"
	wait := func(id string) pr.Condition { return pr.Condition{Kind: pr.KindWait, ID: id} }
	cond := func(k pr.Kind, value string) pr.Condition { return pr.Condition{Kind: k, Value: value} }
	gated := prstatus.Facts{Gates: []person.Blocker{{ID: "tk-gate", Title: "decide the scope"}}}
	owed := prstatus.Facts{Owed: []person.Blocker{{ID: "tk-conv", Title: "should this land as built?"}}}
	machine := prstatus.Facts{Gates: []person.Blocker{{ID: "tk-g", Title: "look at the runs", IssueType: "gate",
		AwaitType: "human", AwaitID: "review-run-failed"}}}
	ended := prstatus.Facts{Gates: gated.Gates, Runs: []prstatus.Run{
		{ID: "tk-run1", Status: "closed", Head: at, Target: "main", ClosedAt: "2026-11-12T09:10:00Z"}}}
	cases := []struct {
		name string
		a    pr.Answer
		f    prstatus.Facts
		want bool
	}{
		{"a human gate the PR waits on is no reason of its own",
			pr.Answer{Conditions: []pr.Condition{wait("tk-gate")}}, gated, false},
		{"…nor is a conversation a person owes that holds the merge",
			pr.Answer{Conditions: []pr.Condition{wait("tk-conv")}}, owed, false},
		{"…nor a gate the walk finds behind the PR's own wait on work",
			pr.Answer{Conditions: []pr.Condition{wait("tk-fix")}}, gated, false},
		{"…nor an unapproved PR's review, which is left once the gate is answered",
			pr.Answer{Conditions: []pr.Condition{cond(pr.KindApproval, ""), wait("tk-gate")}}, gated, false},
		{"…nor a gate a review run's failure filed",
			pr.Answer{Conditions: []pr.Condition{cond(pr.KindReview, ""), wait("tk-g")}}, machine, false},
		{"…nor a side of GitHub's the landing order has yet to read",
			pr.Answer{Conditions: []pr.Condition{cond(pr.KindGitHubUnread, ""), wait("tk-gate")}}, gated, false},
		{"a failed required check beside a gate is its own",
			pr.Answer{Conditions: []pr.Condition{cond(pr.KindCheckFailed, "test"), wait("tk-gate")}}, gated, true},
		{"a hold set by hand beside a bead a person owes is its own",
			pr.Answer{Conditions: []pr.Condition{cond(pr.KindHold, ""), wait("tk-conv")}}, owed, true},
		{"a review thread beside a gate is its own",
			pr.Answer{Conditions: []pr.Condition{cond(pr.KindThread, "T1"), wait("tk-gate")}}, gated, true},
		{"a review thread beside a wait on another open PR is its own",
			pr.Answer{Conditions: []pr.Condition{cond(pr.KindThread, "T1"), wait("tk-b")}},
			prstatus.Facts{PRs: []person.Blocker{{ID: "tk-b", Title: "another PR"}}}, true},
		{"a conflict on an approved PR beside a gate is its own",
			pr.Answer{Conditions: []pr.Condition{cond(pr.KindMergeState, "DIRTY"), wait("tk-gate")}}, gated, true},
		{"a review run that ended with no result beside a gate is its own",
			pr.Answer{Head: at, Target: "main", Conditions: []pr.Condition{cond(pr.KindReview, ""), wait("tk-gate")}}, ended, true},
		{"a failed required check alone is its own",
			pr.Answer{Conditions: []pr.Condition{cond(pr.KindCheckFailed, "test")}}, prstatus.Facts{}, true},
		{"a PR that waits only on an approval has none",
			pr.Answer{Conditions: []pr.Condition{cond(pr.KindApproval, "")}}, prstatus.Facts{}, false},
		{"a ready PR has none", pr.Answer{Ready: true}, prstatus.Facts{}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := prstatus.RenderOwnAttention(c.a, c.f)
			if got != c.want {
				t.Fatalf("RenderOwnAttention = %v, want %v", got, c.want)
			}
			if state := prstatus.Render(c.a, c.f); got && state != prstatus.NeedsAttention {
				t.Fatalf("RenderOwnAttention holds but Render = %s, want needs-attention", state)
			}
		})
	}
}

// The review condition renders with the run's state (specs/tk-1tfzr71.108/
// design.md, section 7): a run attached is the city's work in flight, and a
// closed run with no result at the head, and the gates a run's failure files,
// read needs-attention as the machine's fault, which holds no held: value, so
// none reads as a person's hold or a ruling owed.
func TestTheReviewConditionRendersWithTheRunsState(t *testing.T) {
	const at = "1111111111111111111111111111111111111111"
	attached := pr.Answer{Head: at, Target: "main", Conditions: []pr.Condition{
		{Kind: pr.KindReview}, {Kind: pr.KindWait, ID: "tk-run2"}}}
	live := prstatus.Facts{Runs: []prstatus.Run{
		{ID: "tk-run1", Status: "closed", Head: at, Target: "main", ClosedAt: "2026-11-12T09:10:00Z"},
		{ID: "tk-run2", Status: "open", Head: at, Target: "main"}}}
	if got := prstatus.Render(attached, live); got != prstatus.Merging {
		t.Fatalf("a run attached rendered %s, want the city's work in flight on an approved PR, merging", got)
	}
	if got := prstatus.RenderReasons(attached, live); len(got) != 0 {
		t.Fatalf("a run attached gave reasons %+v, want none", got)
	}

	ended := pr.Answer{Head: at, Target: "main", Conditions: []pr.Condition{{Kind: pr.KindReview}}}
	closed := prstatus.Facts{Runs: []prstatus.Run{
		{ID: "tk-run1", Status: "closed", Head: at, Target: "main", ClosedAt: "2026-11-12T09:10:00Z"},
		{ID: "tk-run2", Status: "closed", Head: at, Target: "main", ClosedAt: "2026-11-12T09:20:00Z"},
		{ID: "tk-run0", Status: "closed", Head: "2222222222222222222222222222222222222222", Target: "main",
			ClosedAt: "2026-11-12T09:30:00Z"}}}
	if got := prstatus.Render(ended, closed); got != prstatus.NeedsAttention {
		t.Fatalf("a closed run with no result at the head rendered %s, want needs-attention", got)
	}
	reasons := prstatus.RenderReasons(ended, closed)
	if len(reasons) != 1 || reasons[0].Held != "" || reasons[0].ID != "tk-run2" {
		t.Fatalf("a closed run with no result gave %+v, want the last run at the head, with no held value", reasons)
	}
	if held := prstatus.RenderHeld(ended, closed); len(held) != 0 {
		t.Fatalf("the machine's fault named held values %v, want none", held)
	}
	withResult := ended
	withResult.ReviewResult = &review.Result{Head: at, Target: "main", Run: "tk-run2"}
	if got := prstatus.RenderReasons(withResult, closed); len(got) != 0 {
		t.Fatalf("a run that recorded a result that did not pass gave %+v, want none", got)
	}

	for _, key := range []string{"review-run-failed", "review-loop-exhausted"} {
		f := prstatus.Facts{Gates: []person.Blocker{{ID: "tk-g", Title: "look at the runs", IssueType: "gate",
			AwaitType: "human", AwaitID: key}}}
		gate := pr.Answer{Conditions: []pr.Condition{{Kind: pr.KindReview}, {Kind: pr.KindWait, ID: "tk-g"}}}
		if got := prstatus.Render(gate, f); got != prstatus.NeedsAttention {
			t.Fatalf("a %s gate rendered %s, want needs-attention", key, got)
		}
		want := []prstatus.Reason{{ID: "tk-g", Title: "look at the runs"}}
		if got := prstatus.RenderReasons(gate, f); !reflect.DeepEqual(got, want) {
			t.Fatalf("a %s gate gave %+v, want %+v, the machine's fault", key, got, want)
		}
		if got := prstatus.Derive(f); got != prstatus.NeedsAttention || len(prstatus.Held(f)) != 0 {
			t.Fatalf("on the old record a %s gate derived %s with held %v, want needs-attention and none", key, got, prstatus.Held(f))
		}
	}
	question := prstatus.Facts{Gates: []person.Blocker{{ID: "tk-q", Title: "which scope?", IssueType: "gate",
		AwaitType: "human", AwaitID: "review-question-scope"}}}
	if got := prstatus.RenderHeld(pr.Answer{}, question); !reflect.DeepEqual(got, []prstatus.Hold{prstatus.HeldGate}) {
		t.Fatalf("a run's question to a person held %v, want a person's hold, gate", got)
	}
}

// A stuck prompt that holds up the city's work on a PR makes the PR need
// attention, whether the evaluator answers for it or the facts alone do, and
// whatever the work would have it read: the review in flight on an approved
// PR, or the rework on one waiting for review. The reason names the prompt in
// its own words, carries no held: value, and is the PR's own, so the PR is an
// ask even beneath another one.
func TestAStuckPromptMakesThePRNeedAttention(t *testing.T) {
	stuck := session.Prompt{Session: "s-1", Bead: "tk-step", Words: "Session s-1 has waited 2h at an approval prompt"}
	inFlight := []pr.Condition{{Kind: pr.KindInFlight, ID: "tk-rework"}}
	cases := map[string]struct {
		a    pr.Answer
		was  prstatus.State
		gate bool
	}{
		"an approved PR in review": {a: pr.Answer{Conditions: []pr.Condition{{Kind: pr.KindWait, ID: "tk-run"}}}, was: prstatus.Merging},
		"a PR in rework":           {a: pr.Answer{Conditions: append([]pr.Condition{{Kind: pr.KindApproval}}, inFlight...)}, was: prstatus.Working},
		"a PR a gate holds too":    {a: pr.Answer{Conditions: inFlight}, was: prstatus.NeedsAttention, gate: true},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			var f prstatus.Facts
			if c.gate {
				f.Gates = []person.Blocker{{ID: "tk-gate", Title: "decide", IssueType: "gate", AwaitType: "human"}}
			}
			if got := prstatus.Render(c.a, f); got != c.was {
				t.Fatalf("without the prompt it reads %s, want %s", got, c.was)
			}
			f.Prompts = []session.Prompt{stuck}
			if got := prstatus.Render(c.a, f); got != prstatus.NeedsAttention {
				t.Errorf("with the prompt it reads %s", got)
			}
			reasons := prstatus.RenderReasons(c.a, f)
			want := prstatus.Reason{Title: stuck.Words}
			if c.gate {
				if len(reasons) != 2 || reasons[0].ID != "tk-gate" || reasons[1] != want {
					t.Errorf("reasons %+v, want the gate, then the prompt", reasons)
				}
			} else if len(reasons) != 1 || reasons[0] != want {
				t.Errorf("reasons %+v, want the prompt alone", reasons)
			}
			if held := prstatus.RenderHeld(c.a, f); c.gate != (len(held) > 0) {
				t.Errorf("held %v", held)
			}
			if !prstatus.RenderOwnAttention(c.a, f) {
				t.Error("the prompt is no reason of the PR's own")
			}
		})
	}
	f := prstatus.Facts{InFlightCount: 1}
	if got := prstatus.Derive(f); got != prstatus.Working {
		t.Fatalf("off the record, without the prompt it reads %s", got)
	}
	f.Prompts = []session.Prompt{stuck}
	if got, reasons := prstatus.Derive(f), prstatus.Reasons(f); got != prstatus.NeedsAttention ||
		!reflect.DeepEqual(reasons, []prstatus.Reason{{Title: stuck.Words}}) || !prstatus.OwnAttention(f) || len(prstatus.Held(f)) != 0 {
		t.Errorf("off the record it reads %s with reasons %+v", got, reasons)
	}
}
