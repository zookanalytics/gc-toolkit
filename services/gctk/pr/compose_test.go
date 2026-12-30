package pr

import (
	"errors"
	"strings"
	"testing"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	"github.com/zookanalytics/gc-toolkit/services/gctk/pr/record"
)

const (
	head    = "abcdef1234567890"
	newHead = "0123456789abcdef"
)

// anchor is the bead that owns the PR: on polecat/A, with a summary and a
// description.
func anchor(meta map[string]string) fake.Bead {
	m := map[string]string{"branch": "polecat/A", "target": "main", "merge_result": "pull_request",
		"pr_summary": "Adds the widget."}
	for k, v := range meta {
		m[k] = v
	}
	return fake.Bead{ID: "A", Title: "feat: add the widget", Status: "open", Description: "Build the widget.",
		CreatedAt: "2026-01-01T00:00:00Z", Metadata: m}
}

func storeWith(beads ...fake.Bead) *fake.Store {
	s := fake.New()
	for _, b := range beads {
		s.Put(b)
	}
	return s
}

func compose(t *testing.T, s gcbd.Store, req Request) *Composition {
	t.Helper()
	got, err := Compose(ledger.New(s), "A", req)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func bodyOf(s string) *string { return &s }

// opened is the body a create of the anchor's PR wrote at head.
func opened(t *testing.T, s gcbd.Store) string {
	t.Helper()
	return compose(t, s, Request{Target: "main", Head: head}).Body
}

func TestComposeANewPR(t *testing.T) {
	s := storeWith(anchor(nil))
	got := compose(t, s, Request{Target: "main", Head: head})
	if got.Title != "feat: add the widget (A)" {
		t.Errorf("title = %q", got.Title)
	}
	if got.Summary != Written || got.BranchBeads != Single {
		t.Errorf("(%q, %q), want written and single", got.Summary, got.BranchBeads)
	}
	for _, want := range []string{
		summaryOpen + "\n## Summary\n\nAdds the widget.\n\n## Refinery handoff\n",
		"- Target: `main`\n- Head: `abcdef12`\n" + summaryClose + "\n",
	} {
		if !strings.Contains(got.Body, want) {
			t.Errorf("body lacks %q:\n%s", want, got.Body)
		}
	}
	if strings.Contains(got.Body, "Build the widget.") {
		t.Errorf("the body publishes the bead's description:\n%s", got.Body)
	}
}

func TestComposeAnOpenPR(t *testing.T) {
	refresh := func(s gcbd.Store, body, at string) *Composition {
		return compose(t, s, Request{Target: "main", Head: at, Body: bodyOf(body)})
	}

	t.Run("a PR merely opened keeps the facts it opened with", func(t *testing.T) {
		s := storeWith(anchor(nil))
		body := opened(t, s)
		if got := refresh(s, body, head); got.Summary != Current || got.Body != body {
			t.Errorf("(%q, %q)", got.Summary, got.Body)
		}
	})

	t.Run("a restamped summary is written in, naming the head", func(t *testing.T) {
		s := storeWith(anchor(nil))
		body := "Above.\n" + opened(t, s) + "Below.\n"
		s.Put(anchor(map[string]string{"pr_summary": "Adds the widget, reworked."}))
		got := refresh(s, body, head)
		if got.Summary != Written {
			t.Fatalf("summary = %q", got.Summary)
		}
		for _, want := range []string{"Above.\n" + summaryOpen + "\n## Summary\n\nAdds the widget, reworked.\n",
			"- Head: `abcdef12`\n" + summaryClose + "\nBelow.\n"} {
			if !strings.Contains(got.Body, want) {
				t.Errorf("body lacks %q:\n%s", want, got.Body)
			}
		}
		if again := refresh(s, got.Body, head); again.Summary != Current {
			t.Errorf("the written region reads %q on the next pass", again.Summary)
		}
	})

	t.Run("a head a rework moved is written in", func(t *testing.T) {
		s := storeWith(anchor(nil))
		got := refresh(s, opened(t, s), newHead)
		if got.Summary != Written || !strings.Contains(got.Body, "- Head: `01234567`\n") {
			t.Errorf("(%q):\n%s", got.Summary, got.Body)
		}
	})

	// The facts after the content are read only for the head they name, so a
	// region whose head fact is worded otherwise stays as it is until its content
	// or its head moves.
	t.Run("a head fact worded otherwise is kept until the head moves", func(t *testing.T) {
		s := storeWith(anchor(nil))
		body := strings.Replace(opened(t, s), "- Head: `abcdef12`",
			"- Head `abcdef12`; anchor declares no pre-open gate (`check_set=`).", 1)
		if !strings.Contains(body, "check_set=") {
			t.Fatalf("the body carries no head fact worded otherwise:\n%s", body)
		}
		if got := refresh(s, body, head); got.Summary != Current || got.Body != body {
			t.Errorf("at its head: (%q):\n%s", got.Summary, got.Body)
		}
		if got := refresh(s, body, newHead); got.Summary != Written || strings.Contains(got.Body, "check_set") ||
			!strings.Contains(got.Body, "- Head: `01234567`\n") {
			t.Errorf("at a head a rework moved: (%q):\n%s", got.Summary, got.Body)
		}
	})

	// tk-tefrxph: a summary that carries a collapsed section of its own, opened
	// on a line of its own, read up to the first `<details>` line never matched
	// the bead's, so every pass edited a body that had not changed.
	t.Run("a summary with its own collapsed section reads current once written", func(t *testing.T) {
		own := "Brief.\n\n<details>\n<summary>The account</summary>\n\nWhat changed.\n\n</details>"
		s := storeWith(anchor(map[string]string{"pr_summary": own}))
		body := opened(t, s)
		if got := refresh(s, body, head); got.Summary != Current {
			t.Errorf("the region a create wrote reads %q", got.Summary)
		}
		s.Put(anchor(map[string]string{"pr_summary": own + "\n\nOne more line."}))
		got := refresh(s, body, head)
		if got.Summary != Written {
			t.Fatalf("a restamp reads %q", got.Summary)
		}
		if again := refresh(s, got.Body, head); again.Summary != Current || again.Body != got.Body {
			t.Errorf("the next pass reads %q", again.Summary)
		}
	})

	t.Run("the summary is read whole, not to a boundary inside it", func(t *testing.T) {
		s := storeWith(anchor(map[string]string{"pr_summary": "Brief.\n\n## Refinery handoff\n\nQuoted."}))
		body := opened(t, s)
		if got := refresh(s, body, head); got.Summary != Current {
			t.Errorf("the region a create wrote reads %q", got.Summary)
		}
		s.Put(anchor(map[string]string{"pr_summary": "Brief."}))
		if got := refresh(s, body, head); got.Summary != Written {
			t.Errorf("a summary that shrank to its first boundary reads %q", got.Summary)
		}
	})

	t.Run("a changed description moves nothing", func(t *testing.T) {
		s := storeWith(anchor(nil))
		body := opened(t, s)
		b := anchor(nil)
		b.Description = "Build the widget, and its stand."
		s.Put(b)
		if got := refresh(s, body, head); got.Summary != Current || got.Body != body {
			t.Errorf("(%q):\n%s", got.Summary, got.Body)
		}
	})

	// An open PR's body can carry the bead's description in a collapsed section
	// below the summary, in the lines the fixture inserts. Such a region reads
	// behind, and its next composition is written without the description.
	t.Run("a region carrying the description below the summary is written without it", func(t *testing.T) {
		s := storeWith(anchor(nil))
		body := strings.Replace(opened(t, s), "Adds the widget.\n", "Adds the widget.\n\n<details>\n"+
			"<summary>Dispatch — what this work was asked to do</summary>\n\nBuild the widget.\n\n</details>\n", 1)
		if !strings.Contains(body, "</details>\n\n## Refinery handoff\n") {
			t.Fatalf("the fixture does not carry the section where an open PR's body carries it:\n%s", body)
		}
		got := refresh(s, body, head)
		if got.Summary != Written || got.Body != opened(t, s) {
			t.Errorf("(%q):\n%s", got.Summary, got.Body)
		}
		if again := refresh(s, got.Body, head); again.Summary != Current {
			t.Errorf("the written region reads %q on the next pass", again.Summary)
		}
	})

	t.Run("a region the line naming the bead stands in for is kept current like any other", func(t *testing.T) {
		s := storeWith(anchor(map[string]string{"pr_summary": ""}))
		body := opened(t, s)
		if !strings.Contains(body, "## Summary\n\nRefinery handoff for `A`.\n") || strings.Contains(body, "Build the widget.") {
			t.Fatalf("a bead with no summary opens with:\n%s", body)
		}
		if got := refresh(s, body, head); got.Summary != Current {
			t.Errorf("the region a create wrote reads %q", got.Summary)
		}
		got := refresh(s, body, newHead)
		if got.Summary != Written || !strings.Contains(got.Body, "## Summary\n\nRefinery handoff for `A`.\n") ||
			!strings.Contains(got.Body, "- Head: `01234567`\n") {
			t.Errorf("a head a rework moved reads (%q):\n%s", got.Summary, got.Body)
		}
	})

	t.Run("a head the summary quotes is not one the facts name", func(t *testing.T) {
		s := storeWith(anchor(map[string]string{"pr_summary": "Fixes what `01234567` broke."}))
		body := opened(t, s)
		if got := refresh(s, body, newHead); got.Summary != Written {
			t.Errorf("reads %q", got.Summary)
		}
	})

	t.Run("an open PR's body written before the markers is left as it stands", func(t *testing.T) {
		s := storeWith(anchor(nil))
		body := "## Summary\n\nOld.\n\n## Refinery handoff\n\n- Issue: `A`\n"
		if got := refresh(s, body, head); got.Summary != Unmanaged || got.Body != body {
			t.Errorf("(%q, %q)", got.Summary, got.Body)
		}
	})

	for name, body := range map[string]string{
		"a hand-written body":   "My own words.\n",
		"a lone marker":         summaryOpen + "\n## Summary\n",
		"a closer above opener": summaryClose + "\n" + summaryOpen + "\n",
	} {
		t.Run(name+" is left as it stands", func(t *testing.T) {
			if got := refresh(storeWith(anchor(nil)), body, head); got.Summary != Unmanaged || got.Body != body {
				t.Errorf("(%q, %q)", got.Summary, got.Body)
			}
		})
	}

	t.Run("a summary stored with carriage returns reads current once written", func(t *testing.T) {
		s := storeWith(anchor(map[string]string{"pr_summary": "Adds the widget.\r\n\r\nAnd its stand.\r\n"}))
		body := opened(t, s)
		if strings.Contains(body, "\r") {
			t.Fatalf("the region a create wrote carries a carriage return: %q", body)
		}
		if got := refresh(s, body, head); got.Summary != Current || got.Body != body {
			t.Errorf("the region a create wrote reads %q", got.Summary)
		}
	})

	t.Run("a body's carriage returns do not hide its markers", func(t *testing.T) {
		s := storeWith(anchor(nil))
		body := strings.ReplaceAll(opened(t, s), "\n", "\r\n")
		if got := refresh(s, body, head); got.Summary != Current || strings.Contains(got.Body, "\r") {
			t.Errorf("(%q, %q)", got.Summary, got.Body)
		}
	})
}

// The region names the target its caller resolved, whatever the bead records: a
// bead with no target opens into the rig's default branch, and a retargeted
// bead's merged_target names its earlier base until its next record.
func TestComposeTheTarget(t *testing.T) {
	for _, c := range []struct {
		name   string
		meta   map[string]string
		target string
	}{
		{"the rig's default branch, for a bead that records no target", map[string]string{"target": ""}, "trunk"},
		{"the new base of a retargeted bead, whose merged_target names the old one",
			map[string]string{"merged_target": "integration/x", "target": "integration/y"}, "integration/y"},
	} {
		got := compose(t, storeWith(anchor(c.meta)), Request{Target: c.target, Head: head})
		if !strings.Contains(got.Body, "- Target: `"+c.target+"`\n") {
			t.Errorf("%s:\n%s", c.name, got.Body)
		}
	}
	// A published region a rework moved the head of is written again, naming the
	// base its caller read the open PR against.
	s := storeWith(anchor(map[string]string{"merged_target": "integration/x", "target": "integration/y"}))
	body := compose(t, s, Request{Target: "integration/x", Head: head}).Body
	got := compose(t, s, Request{Target: "integration/y", Head: newHead, Body: bodyOf(body)})
	if got.Summary != Written || !strings.Contains(got.Body, "- Target: `integration/y`\n") {
		t.Errorf("(%q)\n%s", got.Summary, got.Body)
	}
}

func TestComposeTheBranchBeads(t *testing.T) {
	rider := func(id, created string, meta map[string]string) fake.Bead {
		return fake.Bead{ID: id, Title: "rider " + id, Status: "closed", CreatedAt: created, Metadata: meta}
	}
	beads := func(s gcbd.Store, body string) *Composition {
		return compose(t, s, Request{Target: "main", Head: head, Body: bodyOf(body)})
	}

	t.Run("one bead's work is the PR's own, and gets no section", func(t *testing.T) {
		got := beads(storeWith(anchor(nil)), "Body.\n")
		if got.BranchBeads != Single || got.BranchBeadCount != 1 || got.Body != "Body.\n" {
			t.Errorf("(%q, %d, %q)", got.BranchBeads, got.BranchBeadCount, got.Body)
		}
	})

	t.Run("each record that puts a bead's work on the branch names it", func(t *testing.T) {
		s := storeWith(anchor(nil),
			rider("F", "2026-02-01T00:00:00Z", map[string]string{"fold_target": "polecat/A"}),
			rider("M", "2026-03-01T00:00:00Z", map[string]string{"branch": "polecat/M", "merged_target": "polecat/A", "merge_result": "merged"}),
			rider("P", "2026-03-02T00:00:00Z", map[string]string{"branch": "polecat/P", "merged_target": "polecat/A", "merge_result": record.Merged}),
			rider("Q", "2026-03-03T00:00:00Z", map[string]string{"branch": "polecat/Q", "merged_target": "polecat/A", "merge_result": record.CloseRefused}),
			rider("V", "2026-03-04T00:00:00Z", map[string]string{"branch": "polecat/V", "merged_target": "polecat/A", "merge_result": record.MergedUnvalidatedHead}),
			rider("R", "2026-05-01T00:00:00Z", map[string]string{"branch": "polecat/A", "gc.routed_to": "", "fold_target": "polecat/A"}),
		)
		got := beads(s, "Body.\n")
		want := "Body.\n\n" + beadsOpen + "\n## Beads on this branch\n\nEvery bead whose work is on `polecat/A`. " +
			"Approving this PR approves all of them.\n\n" +
			"- `A` — feat: add the widget _(opener)_\n" +
			"- `F` — rider F\n" +
			"- `M` — rider M _(merged in from `polecat/M`)_\n" +
			"- `P` — rider P _(merged in from `polecat/P`)_\n" +
			"- `Q` — rider Q _(merged in from `polecat/Q`)_\n" +
			"- `V` — rider V _(merged in from `polecat/V`)_\n" +
			"- `R` — rider R\n" + beadsClose + "\n"
		if got.BranchBeads != Written || got.BranchBeadCount != 7 || got.Body != want {
			t.Errorf("(%q, %d):\n%s", got.BranchBeads, got.BranchBeadCount, got.Body)
		}
		if again := beads(s, got.Body); again.BranchBeads != Current || again.Body != got.Body {
			t.Errorf("the next pass reads %q", again.BranchBeads)
		}
	})

	t.Run("a bead that put no work on the branch is left out", func(t *testing.T) {
		s := storeWith(anchor(nil),
			rider("P", "2026-02-01T00:00:00Z", map[string]string{"branch": "polecat/A", "gc.routed_to": "gc-toolkit/gc-toolkit.polecat"}),
			fake.Bead{ID: "D", Title: "dup", Status: "closed", Metadata: map[string]string{"branch": "polecat/A"},
				Edges: []gcbd.Edge{{Type: "duplicates", ID: "A"}}},
			rider("N", "2026-02-01T00:00:00Z", map[string]string{"branch": "polecat/A", "gc.work_outcome": "no-op"}),
			rider("O", "2026-02-01T00:00:00Z", map[string]string{"branch": "polecat/A", "work_outcome": "no-op"}),
			rider("U", "2026-02-01T00:00:00Z", map[string]string{"merged_target": "polecat/A", "merge_result": "pull_request"}),
			rider("E", "2026-02-01T00:00:00Z", map[string]string{"branch": "polecat/E", "merged_target": "polecat/A", "merge_result": record.Pending}),
			rider("X", "2026-02-01T00:00:00Z", map[string]string{"branch": "polecat/X", "merged_target": "polecat/A", "merge_result": record.ClosedUnmerged}),
			fake.Bead{ID: "G", Title: "gate", Status: "open", IssueType: "gate", Metadata: map[string]string{"branch": "polecat/A"}},
			fake.Bead{ID: "W", Title: "wisp", Status: "open", Ephemeral: true, Metadata: map[string]string{"branch": "polecat/A"}},
			fake.Bead{ID: "T", Title: "template", Status: "open", Template: true, Metadata: map[string]string{"fold_target": "polecat/A"}},
		)
		if got := beads(s, "Body.\n"); got.BranchBeads != Single || got.BranchBeadCount != 1 {
			t.Errorf("(%q, %d)", got.BranchBeads, got.BranchBeadCount)
		}
	})

	// A human route is a route like any other: the child stays out until its
	// route clears, as a pool-routed one does.
	t.Run("a child routed to human stays out until its route clears", func(t *testing.T) {
		s := storeWith(anchor(nil), rider("H", "2026-04-01T00:00:00Z", map[string]string{"branch": "polecat/A", "gc.routed_to": "human"}))
		if got := beads(s, "Body.\n"); got.BranchBeads != Single || got.BranchBeadCount != 1 {
			t.Errorf("(%q, %d)", got.BranchBeads, got.BranchBeadCount)
		}
	})

	t.Run("a pool's child that carries a merge_result is an anchor of the branch", func(t *testing.T) {
		s := storeWith(anchor(nil), rider("C", "2026-02-01T00:00:00Z",
			map[string]string{"branch": "polecat/A", "gc.routed_to": "gc-toolkit/gc-toolkit.polecat", "merge_result": "pre_open_gate"}))
		if got := beads(s, "Body.\n"); got.BranchBeadCount != 2 {
			t.Errorf("count = %d", got.BranchBeadCount)
		}
	})

	two := storeWith(anchor(nil), rider("F", "2026-02-01T00:00:00Z", map[string]string{"fold_target": "polecat/A"}))

	t.Run("a section behind is written in place", func(t *testing.T) {
		body := "Body.\n" + beadsOpen + "\nold\n" + beadsClose + "\nAfter.\n"
		got := beads(two, body)
		if got.BranchBeads != Written || !strings.HasPrefix(got.Body, "Body.\n"+beadsOpen+"\n## Beads") ||
			!strings.HasSuffix(got.Body, "- `F` — rider F\n"+beadsClose+"\nAfter.\n") {
			t.Errorf("(%q):\n%s", got.BranchBeads, got.Body)
		}
	})

	t.Run("markers cut into another shape are left as they stand", func(t *testing.T) {
		body := "Body.\n" + beadsOpen + "\nold\n"
		if got := beads(two, body); got.BranchBeads != Unmanaged || got.Body != body {
			t.Errorf("(%q, %q)", got.BranchBeads, got.Body)
		}
	})

	t.Run("a read that fails leaves the section, and the rest is composed", func(t *testing.T) {
		s := &failing{Store: two, key: "fold_target"}
		body := opened(t, storeWith(anchor(nil)))
		got := compose(t, s, Request{Target: "main", Head: newHead, Body: bodyOf(body)})
		if got.BranchBeads != Unread || got.Unread == nil || got.Summary != Written {
			t.Errorf("(%q, %v, %q)", got.BranchBeads, got.Unread, got.Summary)
		}
		if strings.Contains(got.Body, beadsOpen) {
			t.Errorf("a short list was published:\n%s", got.Body)
		}
	})
}

// failing fails each find that selects by key.
type failing struct {
	*fake.Store
	key string
}

func (f *failing) Find(q gcbd.Query) ([]gcbd.Bead, error) {
	if q.Key == f.key {
		return nil, &gcbd.ReadError{Reason: "simulated"}
	}
	return f.Store.Find(q)
}

func TestComposeABeadThatDoesNotRead(t *testing.T) {
	if _, err := Compose(ledger.New(fake.New()), "A", Request{Target: "main", Head: head}); err == nil {
		t.Error("a bead the store does not hold composed")
	}
	s := storeWith(anchor(nil))
	s.FindErr = errors.New("simulated")
	if _, err := Compose(ledger.New(s), "A", Request{Target: "main", Head: head}); err == nil {
		t.Error("a bead whose read failed composed")
	}
}
