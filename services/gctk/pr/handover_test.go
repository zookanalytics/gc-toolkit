package pr_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gh"
	"github.com/zookanalytics/gc-toolkit/services/gctk/pr"
	"github.com/zookanalytics/gc-toolkit/services/gctk/pr/record"
)

// The hand-over of a changed head, and of a half-written record (handover.go).
// An assignment gives a running refinery no turn, so whenever the refinery can
// take a bead's changed head, because nothing holds the bead or only merge
// holds do, the conversations and asks on its PR, the landing order wakes and
// nudges the refinery for it, once no withdrawal and no review run holds that
// head, and for a record it sends back to be validated again. While another
// wait holds the bead, the refinery cannot take it yet, and the order wakes no
// one.

// waking records each wake the order asks for, as "<session>: <message>", and
// err fails each.
type waking struct {
	mu  sync.Mutex
	got []string
	err error
}

func (w *waking) Wake(_ context.Context, session, message string) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.got = append(w.got, session+": "+message)
	return w.err
}

func (w *waking) woken() []string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return slices.Clone(w.got)
}

func (w *waking) fail(err error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.err = err
}

// handing is the landing order's world of admitting, with the refinery's wake.
type handing struct {
	*admitting
	wakes *waking
}

func newHanding(t *testing.T) *handing {
	t.Helper()
	d := newAdmit(t)
	w := &waking{}
	d.l.Wake = w
	return &handing{admitting: d, wakes: w}
}

// wokeOnce fails unless the order has woken the refinery once, for the bead
// and the merge hold that holds it.
func (d *handing) wokeOnce(t *testing.T, holder string) {
	t.Helper()
	got := d.wakes.woken()
	if len(got) != 1 || !strings.HasPrefix(got[0], boundRefinery+": ") || !strings.Contains(got[0], bead) ||
		!strings.Contains(got[0], holder) {
		t.Fatalf("the refinery was woken %d times, want once for %s and %s: %q", len(got), bead, holder, got)
	}
}

// wokeOnceFree fails unless the order has woken the refinery once for the
// bead, with a message that names no merge hold, since nothing holds the bead.
func (d *handing) wokeOnceFree(t *testing.T) {
	t.Helper()
	got := d.wakes.woken()
	if len(got) != 1 || !strings.HasPrefix(got[0], boundRefinery+": ") || !strings.Contains(got[0], bead) ||
		strings.Contains(got[0], " while ") {
		t.Fatalf("the refinery was woken %d times, want once for %s with no merge hold named: %q", len(got), bead, got)
	}
}

// assignedTo fails unless the bead is assigned to want, "" for nobody.
func assignedTo(t *testing.T, d *land, want string) {
	t.Helper()
	if b := d.row(t); b.Assignee != want {
		t.Fatalf("the bead is assigned to %q, want %q", b.Assignee, want)
	}
}

func (d *handing) wokeNone(t *testing.T) {
	t.Helper()
	if got := d.wakes.woken(); len(got) > 0 {
		t.Fatalf("the order woke a session: %q", got)
	}
}

// A head the PR moved to, which the run sends back to the refinery while only a
// conversation holds the bead and no review run is attached, has the refinery
// woken and nudged in the run that sends it back, and its marker cleared, so
// no later run reads the record or wakes the refinery again.
func TestARequeueOnlyAConversationHoldsWakesTheRefinery(t *testing.T) {
	for _, c := range []struct{ name, status, assignee string }{
		{"in the operator's queue", "open", "human"},
		{"held by a sitting", "in_progress", "rig/gc-toolkit.tk-conv"},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := newHanding(t)
			d.conversation(t, c.status, c.assignee, "")
			d.pr.Facts.HeadRefOid = other
			o := d.once(t)
			is(t, o, pr.ActRequeued)
			says(t, o, "only conversation tk-conv holds the bead, so the refinery was woken and nudged", "the marker is cleared")
			d.wokeOnce(t, "tk-conv")
			b := d.row(t)
			if b.Status != "open" || b.Assignee != boundRefinery {
				t.Fatalf("the requeue left the bead %s under %s", b.Status, b.Assignee)
			}
			meta(t, b, map[string]string{"merge_result": record.HeadChanged, "observed_pr_head_sha": other,
				"pr_reconcile_pending": "<absent>"})
			if out := d.reconcile(t, pr.Options{}); len(out) != 0 {
				t.Fatalf("the hand-over left the record for another run: %+v", out)
			}
			d.wokeOnce(t, "tk-conv")
		})
	}
}

// A head a review run's repair pushed waits on that run while it is attached:
// the requeue keeps the marker and the bead assigned to nobody, since Gas City
// retires a run whose input bead an agent outside it is assigned, and wakes no
// one. The first run that decides the record while the review run lives reads
// no PR and writes nothing, and neither does a run after it in which nothing
// changed. The first run after the review run ends wakes the refinery, which
// can take a bead only the conversation holds, and hands the head to it in
// the write that clears the marker.
func TestAReviewRunsEndHandsAHeadAConversationHoldsToTheRefinery(t *testing.T) {
	d := newHanding(t)
	d.conversation(t, "open", "human", "")
	is(t, d.once(t), pr.ActPoured)
	d.store.List(bead, "tk-run1", "tk-conv")
	d.pr.Facts.HeadRefOid = other
	o := d.once(t)
	is(t, o, pr.ActRequeued)
	says(t, o, "waits on review run tk-run1")
	meta(t, d.row(t), map[string]string{"merge_result": record.HeadChanged, "pr_reconcile_pending": "true"})
	assignedTo(t, d.land, "")
	d.wokeNone(t)

	o = d.run(t)
	is(t, o, pr.ActChecked)
	says(t, o, "waits on review run tk-run1")
	readsNoGitHub(t, d.land)
	if w := d.runWrites(); len(w) != 0 {
		t.Fatalf("a run that found the head still waiting on its run wrote the bead %+v", w)
	}
	is(t, d.run(t), pr.ActChecked)
	readsNoGitHub(t, d.land)
	if w := d.runWrites(); len(w) > 0 {
		t.Fatalf("a run in which nothing changed wrote the bead: %+v", w)
	}
	meta(t, d.row(t), map[string]string{"pr_reconcile_pending": "true"})
	assignedTo(t, d.land, "")
	d.wokeNone(t)

	d.end(t, "tk-run1", "pass", "2026-11-12T09:30:00Z")
	d.store.List(bead, "tk-conv")
	o = d.once(t)
	is(t, o, pr.ActSettled)
	says(t, o, "only conversation tk-conv holds the bead, so the refinery was woken and nudged", "the marker is cleared")
	d.wokeOnce(t, "tk-conv")
	meta(t, d.row(t), map[string]string{"merge_result": record.HeadChanged, "pr_reconcile_pending": "<absent>"})
	assignedTo(t, d.land, boundRefinery)
}

// A changed head that nothing holds is the refinery's to take, and an
// assignment alone gives a running refinery no turn, so the order wakes and
// nudges the refinery for it, as it does for one only merge holds hold. A
// requeue with no run attached assigns the bead to the refinery and keeps the
// marker in its own write, wakes it, and only then clears the marker, and a head a
// review run pushed waits on that run, with the bead assigned to nobody until
// the first run after it ends hands the head over and wakes the refinery.
func TestAChangedHeadNothingHoldsWakesTheRefinery(t *testing.T) {
	t.Run("no run attached", func(t *testing.T) {
		d := newHanding(t)
		d.pr.Facts.HeadRefOid = other
		o := d.once(t)
		is(t, o, pr.ActRequeued)
		says(t, o, "nothing holds the bead, so the refinery was woken and nudged", "the marker is cleared")
		ws := d.runWrites()
		if len(ws) != 2 || !slices.Contains(ws[0].Args, "--assignee="+boundRefinery) ||
			slices.Contains(ws[0].Args, "pr_reconcile_pending") || !slices.Contains(ws[1].Args, "pr_reconcile_pending") {
			t.Fatalf("the requeue wrote %+v, want the requeue that assigns the bead to the refinery and keeps the "+
				"marker, then the settle that clears the marker", ws)
		}
		d.wokeOnceFree(t)
		meta(t, d.row(t), map[string]string{"merge_result": record.HeadChanged, "observed_pr_head_sha": other,
			"pr_reconcile_pending": "<absent>"})
		assignedTo(t, d.land, boundRefinery)
		if out := d.reconcile(t, pr.Options{}); len(out) != 0 {
			t.Fatalf("the hand-over left the record for another run: %+v", out)
		}
		d.wokeOnceFree(t)
	})
	t.Run("a run attached", func(t *testing.T) {
		d := newHanding(t)
		is(t, d.once(t), pr.ActPoured)
		d.pr.Facts.HeadRefOid = other
		is(t, d.once(t), pr.ActRequeued)
		meta(t, d.row(t), map[string]string{"pr_reconcile_pending": "true"})
		assignedTo(t, d.land, "")
		d.wokeNone(t)
		d.end(t, "tk-run1", "pass", "2026-11-12T09:30:00Z")
		o := d.once(t)
		is(t, o, pr.ActSettled)
		says(t, o, "nothing holds the bead, so the refinery was woken and nudged",
			"the bead is assigned to the refinery and the marker is cleared")
		d.wokeOnceFree(t)
		meta(t, d.row(t), map[string]string{"merge_result": record.HeadChanged, "pr_reconcile_pending": "<absent>"})
		assignedTo(t, d.land, boundRefinery)
	})
}

// While a review run attached to the bead, or a withdrawal open on it, holds a
// changed head from the refinery, the bead is open and assigned to nobody,
// where core's spawn-storm-detect counts a bead that carries a
// rejection_reason as work sent back to its pool. So the requeue records the
// head found and no reason, and so does each run while the hold lasts. The
// hand-over records why the head goes back, naming the head the refinery
// validated and the one found, in the write that assigns the bead to the
// refinery.
func TestAHeldHeadRecordsWhyItGoesBackOnlyAtItsHandOver(t *testing.T) {
	because := func(found string) string {
		return "PR head changed after refinery validation (" + head + " -> " + found + "); quality gates must run again"
	}
	held := func(t *testing.T, d *handing, found string) {
		t.Helper()
		b := d.row(t)
		if b.Status != "open" || b.Assignee != "" {
			t.Fatalf("the held head left the bead %s under %q, want open and assigned to nobody", b.Status, b.Assignee)
		}
		meta(t, b, map[string]string{"merge_result": record.HeadChanged, "observed_pr_head_sha": found, "pr_head_sha": head,
			"pr_reconcile_pending": "true", "rejection_reason": "<absent>"})
	}
	handedOver := func(t *testing.T, d *handing, found string) {
		t.Helper()
		var why []fake.Write
		for _, w := range d.runWrites() {
			if w.ID == bead && slices.ContainsFunc(w.Args, func(a string) bool { return strings.HasPrefix(a, "rejection_reason") }) {
				why = append(why, w)
			}
		}
		if len(why) != 1 || !slices.Contains(why[0].Args, "--assignee="+boundRefinery) ||
			!slices.Contains(why[0].Args, "rejection_reason="+because(found)) {
			t.Fatalf("the hand-over recorded why in %+v, want once, in a write that assigns the bead to the refinery", why)
		}
		meta(t, d.row(t), map[string]string{"rejection_reason": because(found), "pr_reconcile_pending": "<absent>"})
		assignedTo(t, d.land, boundRefinery)
	}
	t.Run("a review run attached", func(t *testing.T) {
		d := newHanding(t)
		is(t, d.once(t), pr.ActPoured)
		d.pr.Facts.HeadRefOid = other
		is(t, d.once(t), pr.ActRequeued)
		held(t, d, other)
		is(t, d.once(t), pr.ActChecked)
		held(t, d, other)
		d.end(t, "tk-run1", "pass", "2026-11-12T09:30:00Z")
		is(t, d.once(t), pr.ActSettled)
		handedOver(t, d, other)
	})
	t.Run("a withdrawal open", func(t *testing.T) {
		d := newHanding(t)
		d.pr.Reviews = []gh.Review{approved(100, "operator", older)}
		d.pr.Threads = []gh.Thread{{ID: "T1", Comments: []gh.Comment{carried(300, 100)}}}
		d.conversation(t, "open", "human", "")
		d.pr.Facts.HeadRefOid = later
		id := d.withdraw(t, head)
		d.holdOnAsks(id, "tk-conv")
		d.github.Fail["AddReaction"] = errUnmarked
		_, o := d.onceTaking(t)
		is(t, o, pr.ActRequeued)
		held(t, d, later)
		delete(d.github.Fail, "AddReaction")
		d.holdOnAsks("tk-conv", d.theAsk(t))
		_, o = d.onceTaking(t)
		is(t, o, pr.ActSettled)
		handedOver(t, d, later)
	})
}

// A conversation beside another wait wakes no one, since the bead is not the
// refinery's to take while that wait holds it, as with a human gate: the
// requeue assigns the bead to the refinery and keeps the marker. An ask is
// the review run's work, a merge hold find-work takes the bead past as it does
// a conversation, so the refinery is woken for an ask beside the conversation
// and for an ask alone. find-work reads only an open ask as one, so an ask at
// another status holds the bead as other work does, and wakes no one.
func TestWhatElseHoldsTheBeadDecidesTheWake(t *testing.T) {
	t.Run("a human gate", func(t *testing.T) {
		d := newHanding(t)
		d.conversation(t, "open", "human", "")
		d.gate(t, "tk-gate", "a-question")
		d.store.List(bead, "tk-conv", "tk-gate")
		d.pr.Facts.HeadRefOid = other
		o := d.once(t)
		is(t, o, pr.ActRequeued)
		says(t, o, "keeps the marker", "wait tk-gate holds the bead")
		meta(t, d.row(t), map[string]string{"merge_result": record.HeadChanged, "pr_reconcile_pending": "true"})
		assignedTo(t, d.land, boundRefinery)
		d.wokeNone(t)
	})
	t.Run("an ask", func(t *testing.T) {
		d := newHanding(t)
		d.conversation(t, "open", "human", "")
		id := d.ask(t, "rename the flag")
		d.store.List(bead, "tk-conv", id)
		d.pr.Facts.HeadRefOid = other
		o := d.once(t)
		is(t, o, pr.ActRequeued)
		says(t, o, "conversation tk-conv", "ask "+id, "hold the bead, so the refinery was woken and nudged")
		meta(t, d.row(t), map[string]string{"pr_reconcile_pending": "<absent>"})
		d.wokeOnce(t, "tk-conv")
	})
	t.Run("an ask alone", func(t *testing.T) {
		d := newHanding(t)
		id := d.ask(t, "rename the flag")
		d.pr.Facts.HeadRefOid = other
		o := d.once(t)
		is(t, o, pr.ActRequeued)
		says(t, o, "only ask "+id+" holds the bead, so the refinery was woken and nudged")
		meta(t, d.row(t), map[string]string{"pr_reconcile_pending": "<absent>"})
		d.wokeOnce(t, id)
	})
	t.Run("an ask that is not open", func(t *testing.T) {
		d := newHanding(t)
		d.conversation(t, "open", "human", "")
		id := d.ask(t, "rename the flag")
		a, _ := d.store.Row(id)
		a.Status = "deferred"
		d.store.Put(a)
		d.store.List(bead, "tk-conv", id)
		d.pr.Facts.HeadRefOid = other
		o := d.once(t)
		is(t, o, pr.ActRequeued)
		says(t, o, "wait "+id+" holds the bead")
		meta(t, d.row(t), map[string]string{"merge_result": record.HeadChanged, "pr_reconcile_pending": "true"})
		assignedTo(t, d.land, boundRefinery)
		d.wokeNone(t)
	})
}

// A wake that does not land keeps the marker and records nothing else, as an act
// that does not complete records nothing, on a bead already assigned to the
// refinery, and the next run wakes the refinery again and clears the marker,
// whether a conversation holds the bead or nothing does.
func TestAWakeThatDoesNotLandIsMadeAgainByTheNextRun(t *testing.T) {
	for _, c := range []struct {
		name, held string
		hold       func(t *testing.T, d *handing)
	}{
		{"a conversation holds the bead", "only conversation tk-conv holds the bead", func(t *testing.T, d *handing) {
			d.conversation(t, "open", "human", "")
		}},
		{"nothing holds the bead", "nothing holds the bead", func(*testing.T, *handing) {}},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := newHanding(t)
			c.hold(t, d)
			d.wakes.fail(errors.New("gc session nudge rig/gc-toolkit.refinery: exit 1: the session is closed"))
			d.pr.Facts.HeadRefOid = other
			o := d.once(t)
			is(t, o, pr.ActRetry)
			says(t, o, c.held+", and the refinery's wake did not land", "the session is closed")
			meta(t, d.row(t), map[string]string{"merge_result": record.HeadChanged, "pr_reconcile_pending": "true"})
			assignedTo(t, d.land, boundRefinery)
			d.wakes.fail(nil)
			is(t, d.run(t), pr.ActSettled)
			meta(t, d.row(t), map[string]string{"pr_reconcile_pending": "<absent>"})
			assignedTo(t, d.land, boundRefinery)
			if got := d.wakes.woken(); len(got) != 2 {
				t.Fatalf("the refinery was asked to wake %d times, want the failed wake and one more: %q", len(got), got)
			}
		})
	}
}

// seeing is a refinery that takes its turn the moment it is woken, before the
// run's next write: it keeps the bead's row as the store holds it then.
type seeing struct {
	d    *handing
	rows []fake.Bead
}

func (s *seeing) Wake(context.Context, string, string) error {
	b, _ := s.d.store.Row(bead)
	s.rows = append(s.rows, b)
	return nil
}

// The refinery is woken only once the bead is assigned to it, so a refinery
// that takes its turn the moment the wake reaches it, before the run's last
// write, lists the bead at its find-work. The marker is still set then, so a
// run that stops before its last write leaves the next run to wake the
// refinery again. Both runs that wake it do so, the one that requeues the head
// and the first one after a review run ends, whether a conversation holds the
// bead or nothing does.
func TestTheRefineryIsWokenOnlyOnceTheBeadIsAssignedToIt(t *testing.T) {
	for _, held := range []struct {
		name  string
		waits []string
	}{
		{"a conversation holds the bead", []string{"tk-conv"}},
		{"nothing holds the bead", nil},
	} {
		for _, c := range []struct {
			name   string
			action string
			before func(t *testing.T, d *handing)
		}{
			{"in the run that requeues the head", pr.ActRequeued, func(_ *testing.T, d *handing) {
				d.pr.Facts.HeadRefOid = other
			}},
			{"in the first run after a review run ends", pr.ActSettled, func(t *testing.T, d *handing) {
				is(t, d.once(t), pr.ActPoured)
				d.store.List(bead, append([]string{"tk-run1"}, held.waits...)...)
				d.pr.Facts.HeadRefOid = other
				is(t, d.once(t), pr.ActRequeued)
				d.end(t, "tk-run1", "pass", "2026-11-12T09:30:00Z")
				if len(held.waits) == 0 {
					d.store.Unlist(bead)
				} else {
					d.store.List(bead, held.waits...)
				}
			}},
		} {
			t.Run(held.name+", "+c.name, func(t *testing.T) {
				d := newHanding(t)
				if len(held.waits) > 0 {
					d.conversation(t, "open", "human", "")
				}
				woken := &seeing{d: d}
				d.l.Wake = woken
				c.before(t, d)
				is(t, d.once(t), c.action)
				if len(woken.rows) != 1 {
					t.Fatalf("the refinery was woken %d times, want once", len(woken.rows))
				}
				if b := woken.rows[0]; b.Status != "open" || b.Assignee != boundRefinery || b.Metadata["pr_reconcile_pending"] != "true" {
					t.Fatalf("the wake reached the refinery with the bead %s under %q and marker %q, want open under %s and marked",
						b.Status, b.Assignee, b.Metadata["pr_reconcile_pending"], boundRefinery)
				}
				meta(t, d.row(t), map[string]string{"merge_result": record.HeadChanged, "pr_reconcile_pending": "<absent>"})
				assignedTo(t, d.land, boundRefinery)
			})
		}
	}
}

// A withdrawal that held a changed head from the refinery, carried out while a
// conversation holds the bead, has the refinery woken in the run that carries
// it out. An inline comment the city has not taken holds the withdrawal open
// until the take's mark on it lands, and the comment's ask is a merge hold
// beside the conversation.
func TestAWithdrawalCarriedOutWhileAConversationHoldsTheBeadWakesTheRefinery(t *testing.T) {
	d := newHanding(t)
	d.pr.Reviews = []gh.Review{approved(100, "operator", older)}
	d.pr.Threads = []gh.Thread{{ID: "T1", Comments: []gh.Comment{carried(300, 100)}}}
	d.conversation(t, "open", "human", "")
	d.pr.Facts.HeadRefOid = later
	id := d.withdraw(t, head)
	d.holdOnAsks(id, "tk-conv")
	d.github.Fail["AddReaction"] = errUnmarked
	_, o := d.onceTaking(t)
	is(t, o, pr.ActRequeued)
	meta(t, d.row(t), map[string]string{"merge_result": record.HeadChanged, "pr_reconcile_pending": "true"})
	assignedTo(t, d.land, "")
	d.wokeNone(t)

	delete(d.github.Fail, "AddReaction")
	ask := d.theAsk(t)
	// The store's blocked listing leaves the withdrawal out once the run closes
	// it, so the hand-over after the carry reads the conversation and the ask.
	d.holdOnAsks("tk-conv", ask)
	take, o := d.onceTaking(t)
	is(t, take, pr.ActTaken)
	is(t, o, pr.ActSettled)
	says(t, o, "only ask "+ask+" and conversation tk-conv hold the bead, so the refinery was woken and nudged")
	if status(t, d.land, id) != "closed" {
		t.Fatalf("the withdrawal is %s", status(t, d.land, id))
	}
	d.wokeOnce(t, "tk-conv")
	meta(t, d.row(t), map[string]string{"pr_reconcile_pending": "<absent>"})
	assignedTo(t, d.land, boundRefinery)
}

// A withdrawal carried out while a review run is still attached leaves the
// changed head waiting on that run: the marker stays and no one is woken, and
// the first run after the review run ends hands the head to the refinery. An
// inline comment the city has not taken holds the withdrawal open until the
// take's mark on it lands.
func TestAWithdrawalCarriedOutWhileARunIsAttachedWaitsOnTheRun(t *testing.T) {
	d := newHanding(t)
	d.pr.Reviews = []gh.Review{approved(100, "operator", older)}
	d.pr.Threads = []gh.Thread{{ID: "T1", Comments: []gh.Comment{carried(300, 100)}}}
	d.conversation(t, "open", "human", "")
	d.github.Fail["AddReaction"] = errUnmarked
	_, o := d.onceTaking(t)
	is(t, o, pr.ActPoured)
	ask := d.theAsk(t)
	d.pr.Facts.HeadRefOid = later
	id := d.withdraw(t, head)
	d.holdOnAsks(id, "tk-run1", "tk-conv", ask)
	_, o = d.onceTaking(t)
	is(t, o, pr.ActRequeued)
	meta(t, d.row(t), map[string]string{"merge_result": record.HeadChanged, "pr_reconcile_pending": "true"})
	d.wokeNone(t)

	delete(d.github.Fail, "AddReaction")
	d.holdOnAsks("tk-run1", "tk-conv", ask)
	take, o := d.onceTaking(t)
	is(t, take, pr.ActTaken)
	is(t, o, pr.ActChecked)
	says(t, o, "waits on review run tk-run1")
	if status(t, d.land, id) != "closed" {
		t.Fatalf("the withdrawal is %s", status(t, d.land, id))
	}
	meta(t, d.row(t), map[string]string{"pr_reconcile_pending": "true"})
	d.wokeNone(t)

	d.end(t, "tk-run1", "pass", "2026-11-12T09:30:00Z")
	d.store.List(bead, "tk-conv", ask)
	o = d.once(t)
	is(t, o, pr.ActSettled)
	says(t, o, "only ask "+ask+" and conversation tk-conv hold the bead, so the refinery was woken and nudged")
	d.wokeOnce(t, "tk-conv")
	meta(t, d.row(t), map[string]string{"pr_reconcile_pending": "<absent>"})
}

// A requeue whose read of what holds the bead fails keeps the marker and
// records nothing else, as an act that does not complete records nothing, and
// the next run reads the bead's holds again, wakes the refinery for the
// conversation and clears the marker.
func TestARequeueThatCannotReadWhatHoldsTheBeadLeavesTheWakeToTheNextRun(t *testing.T) {
	d := newHanding(t)
	d.conversation(t, "open", "human", "")
	d.pr.Facts.HeadRefOid = other
	d.refresh(t)
	d.store.BlockedErr = errors.New("bd's blocked listing did not answer")
	o := d.run(t)
	is(t, o, pr.ActRetry)
	says(t, o, "what holds the bead did not read", "bd's blocked listing did not answer")
	if w := d.runWrites(); len(w) != 1 {
		t.Fatalf("the run wrote %d times, want the requeue alone: %+v", len(w), w)
	}
	meta(t, d.row(t), map[string]string{"merge_result": record.HeadChanged, "observed_pr_head_sha": other,
		"pr_reconcile_pending": "true"})
	d.wokeNone(t)

	d.store.BlockedErr = nil
	o = d.run(t)
	is(t, o, pr.ActSettled)
	says(t, o, "only conversation tk-conv holds the bead, so the refinery was woken and nudged")
	d.wokeOnce(t, "tk-conv")
	meta(t, d.row(t), map[string]string{"pr_reconcile_pending": "<absent>"})
}

// halfWritten puts the bead as a writer that died between the publication's
// two writes leaves it: open, assigned to assignee, "" for nobody, with the
// marker, the PR the refinery may reuse and part of the record.
func (d *handing) halfWritten(assignee string) {
	d.md = map[string]string{"branch": branch, "pr_reconcile_pending": "true", "existing_pr": prURL,
		"pr_url": prURL, "pr_head_sha": head}
	d.put("open", assignee)
}

// wokeForTheRecord fails unless the order has woken the refinery once for the
// bead, with a message that says its record is incomplete, not that its head
// changed, and names no merge hold, since nothing holds the bead.
func (d *handing) wokeForTheRecord(t *testing.T) {
	t.Helper()
	d.wokeOnceFree(t)
	if got := d.wakes.woken()[0]; !strings.Contains(got, "PR record incomplete on "+bead) || strings.Contains(got, "head changed") {
		t.Fatalf("the refinery was woken with %q, want the bead's record named incomplete", got)
	}
}

// A half-written record that nothing holds is the refinery's to take, and an
// assignment alone gives a running refinery no turn, so the order sends the
// record back to the refinery with the marker kept, wakes and nudges the
// refinery with a message that says the record is incomplete, and only then
// clears the marker, so no later run reads the record or wakes the refinery
// again.
func TestAHalfWrittenRecordNothingHoldsWakesTheRefinery(t *testing.T) {
	for _, c := range []struct{ name, assignee string }{
		{"the refinery's", boundRefinery},
		{"nobody's", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := newHanding(t)
			d.halfWritten(c.assignee)
			o := d.once(t)
			is(t, o, pr.ActRevalidate)
			says(t, o, "the record was half written", "nothing holds the bead, so the refinery was woken and nudged",
				"the marker is cleared")
			d.wokeForTheRecord(t)
			ws := d.runWrites()
			if len(ws) != 2 || !slices.Contains(ws[0].Args, "--assignee="+boundRefinery) ||
				slices.Contains(ws[0].Args, "pr_reconcile_pending") || !slices.Contains(ws[1].Args, "pr_reconcile_pending") {
				t.Fatalf("the revalidation wrote %+v, want the record sent back to the refinery with the marker "+
					"kept, then the settle that clears the marker", ws)
			}
			b := d.row(t)
			if b.Status != "open" || b.Assignee != boundRefinery {
				t.Fatalf("the revalidation left the bead %s under %q", b.Status, b.Assignee)
			}
			meta(t, b, map[string]string{"merge_result": record.Incomplete, "existing_pr": prURL, "pr_url": "<absent>",
				"pr_head_sha": "<absent>", "pr_reconcile_pending": "<absent>"})
			if out := d.reconcile(t, pr.Options{}); len(out) != 0 {
				t.Fatalf("the revalidation left the record for another run: %+v", out)
			}
			d.wokeForTheRecord(t)
		})
	}
}

// A wake that does not land after a half-written record goes back keeps the
// marker, and the next run hands the record over: it wakes the refinery again
// and clears the marker.
func TestAHalfWrittenRecordsWakeThatDoesNotLandIsMadeAgainByTheNextRun(t *testing.T) {
	d := newHanding(t)
	d.halfWritten("")
	d.wakes.fail(errors.New("gc session nudge rig/gc-toolkit.refinery: exit 1: the session is closed"))
	o := d.once(t)
	is(t, o, pr.ActRetry)
	says(t, o, "nothing holds the bead, and the refinery's wake did not land", "the session is closed")
	meta(t, d.row(t), map[string]string{"merge_result": record.Incomplete, "pr_reconcile_pending": "true"})
	assignedTo(t, d.land, boundRefinery)
	d.wakes.fail(nil)
	is(t, d.run(t), pr.ActRevalidate)
	meta(t, d.row(t), map[string]string{"merge_result": record.Incomplete, "pr_reconcile_pending": "<absent>"})
	assignedTo(t, d.land, boundRefinery)
	if got := d.wakes.woken(); len(got) != 2 || !strings.Contains(got[1], "PR record incomplete on "+bead) {
		t.Fatalf("the refinery was asked to wake %q, want the failed wake and one more for the record", got)
	}
}

// While another wait holds the bead, such as a human gate, the refinery cannot
// take it yet: the write that sends a half-written record back assigns the
// bead to the refinery and keeps the marker, and the order wakes no one. A run
// while the gate stays open writes nothing, and once the gate closes with a
// conversation still open, the next run wakes the refinery for the record and
// clears the marker.
func TestAHalfWrittenRecordAnotherWaitHoldsIsHandedOverOnceItCloses(t *testing.T) {
	d := newHanding(t)
	d.halfWritten("")
	d.conversation(t, "open", "human", "")
	d.gate(t, "tk-gate", "a-question")
	d.store.List(bead, "tk-conv", "tk-gate")
	is(t, d.once(t), pr.ActRevalidate)
	if ws := d.runWrites(); len(ws) != 1 {
		t.Fatalf("the revalidation wrote %d times, want the one write that sends the record back: %+v", len(ws), ws)
	}
	meta(t, d.row(t), map[string]string{"merge_result": record.Incomplete, "pr_reconcile_pending": "true"})
	assignedTo(t, d.land, boundRefinery)
	d.wokeNone(t)

	o := d.run(t)
	is(t, o, pr.ActChecked)
	says(t, o, "wait tk-gate holds the bead")
	if ws := d.runWrites(); len(ws) != 0 {
		t.Fatalf("a run while the gate stays open wrote the bead: %+v", ws)
	}
	d.wokeNone(t)

	d.clear(t, "tk-gate", "2026-11-12T09:30:00Z")
	d.store.List(bead, "tk-conv")
	o = d.run(t)
	is(t, o, pr.ActRevalidate)
	says(t, o, "only conversation tk-conv holds the bead, so the refinery was woken and nudged")
	if got := d.wakes.woken(); len(got) != 1 || !strings.Contains(got[0], "PR record incomplete on "+bead) {
		t.Fatalf("the refinery was woken %q, want once for the incomplete record", got)
	}
	meta(t, d.row(t), map[string]string{"merge_result": record.Incomplete, "pr_reconcile_pending": "<absent>"})
}

// A revalidation whose read of what holds the bead fails sends the record back
// with the marker kept and records nothing else, and the next run reads the
// bead's holds again, wakes the refinery and clears the marker.
func TestAHalfWrittenRecordThatCannotReadWhatHoldsTheBeadLeavesTheWakeToTheNextRun(t *testing.T) {
	d := newHanding(t)
	d.halfWritten("")
	d.refresh(t)
	d.store.BlockedErr = errors.New("bd's blocked listing did not answer")
	o := d.run(t)
	is(t, o, pr.ActRetry)
	says(t, o, "what holds the bead did not read", "bd's blocked listing did not answer")
	if w := d.runWrites(); len(w) != 1 {
		t.Fatalf("the run wrote %d times, want the revalidation alone: %+v", len(w), w)
	}
	meta(t, d.row(t), map[string]string{"merge_result": record.Incomplete, "pr_reconcile_pending": "true"})
	assignedTo(t, d.land, "")
	d.wokeNone(t)

	d.store.BlockedErr = nil
	is(t, d.run(t), pr.ActRevalidate)
	d.wokeForTheRecord(t)
	meta(t, d.row(t), map[string]string{"pr_reconcile_pending": "<absent>"})
	assignedTo(t, d.land, boundRefinery)
}

// A requeue behind a conversation and a human gate assigns the bead to the
// refinery, keeps the marker and wakes no one, and a run while the gate stays
// open decides the record in its pass, reads no PR, writes nothing and wakes no
// one. Once the gate closes with the conversation still open, Gas City gives
// the refinery no turn: the bead is not ready while the conversation holds it,
// and core's cascade nudge sends nothing while another blocker remains. So the
// next run wakes the refinery once and clears the marker, and a run after it
// reads nothing of the bead and wakes no one.
func TestAGateThatClosesBesideAConversationHasTheRefineryWoken(t *testing.T) {
	d := newHanding(t)
	d.conversation(t, "open", "human", "")
	d.gate(t, "tk-gate", "a-question")
	d.store.List(bead, "tk-conv", "tk-gate")
	d.pr.Facts.HeadRefOid = other
	o := d.once(t)
	is(t, o, pr.ActRequeued)
	says(t, o, "keeps the marker", "wait tk-gate holds the bead")
	meta(t, d.row(t), map[string]string{"merge_result": record.HeadChanged, "pr_reconcile_pending": "true"})
	assignedTo(t, d.land, boundRefinery)
	d.wokeNone(t)

	o = d.run(t)
	is(t, o, pr.ActChecked)
	says(t, o, "wait tk-gate holds the bead")
	readsNoGitHub(t, d.land)
	if ws := d.runWrites(); len(ws) != 0 {
		t.Fatalf("a run while the gate stays open wrote the bead: %+v", ws)
	}
	d.wokeNone(t)

	d.clear(t, "tk-gate", "2026-11-12T09:30:00Z")
	d.store.List(bead, "tk-conv")
	o = d.run(t)
	is(t, o, pr.ActSettled)
	says(t, o, "only conversation tk-conv holds the bead, so the refinery was woken and nudged", "the marker is cleared")
	d.wokeOnce(t, "tk-conv")
	meta(t, d.row(t), map[string]string{"merge_result": record.HeadChanged, "pr_reconcile_pending": "<absent>"})
	assignedTo(t, d.land, boundRefinery)
	if out := d.reconcile(t, pr.Options{}); len(out) != 0 {
		t.Fatalf("the hand-over left the record for another run: %+v", out)
	}
	d.wokeOnce(t, "tk-conv")
}

// The converse path. A review run's repair moved the PR's head while the gate
// its spent loop filed, and the conversation engaged on that gate, held the
// bead, so the requeue keeps the marker and wakes no one. The sitting then
// rules a rework: it files the ask, answers the gate and stays, its
// conversation waiting on the ask. The next run wakes the refinery once, and
// no run pours the review run that takes the ask until the refinery has
// recorded the head it validated. Nothing else gives the order a turn.
func TestARuledReworkBesideAStayingConversationGetsItsReviewRun(t *testing.T) {
	d := newHanding(t)
	d.conversation(t, "open", "human", "")
	d.gate(t, "tk-gate", "review-loop-exhausted")
	d.store.List(bead, "tk-conv", "tk-gate")
	d.pr.Facts.HeadRefOid = other
	is(t, d.once(t), pr.ActRequeued)
	meta(t, d.row(t), map[string]string{"merge_result": record.HeadChanged, "pr_reconcile_pending": "true"})
	d.wokeNone(t)

	ask := d.ask(t, "Rework the PR to the design the sitting ruled.")
	c, _ := d.store.Row("tk-conv")
	c.Edges = append(c.Edges, gcbd.Edge{Type: gcbd.EdgeBlocks, ID: ask, Title: "the rework", Status: "open", IssueType: "task"})
	d.store.Put(c)
	d.store.List("tk-conv", ask)
	d.clear(t, "tk-gate", "2026-11-12T09:30:00Z")
	d.store.List(bead, "tk-conv", ask)
	o := d.run(t)
	is(t, o, pr.ActSettled)
	says(t, o, "ask "+ask, "conversation tk-conv", "so the refinery was woken and nudged")
	d.wokeOnce(t, "tk-conv")
	meta(t, d.row(t), map[string]string{"merge_result": record.HeadChanged, "pr_reconcile_pending": "<absent>"})
	assignedTo(t, d.land, boundRefinery)

	if out := d.reconcile(t, pr.Options{}); len(out) != 0 || d.runs.count() != 0 {
		t.Fatalf("a run before the refinery recorded the head decided %+v and poured %d runs", out, d.runs.count())
	}
	if err := d.l.Record(bead, publication(other)); err != nil {
		t.Fatal(err)
	}
	is(t, d.run(t), pr.ActPoured)
	if n := d.runs.count(); n != 1 || d.runs.vars[0]["head"] != other {
		t.Fatalf("the order poured %d runs with %v, want one at %s", n, d.runs.vars, other)
	}
	d.wokeOnce(t, "tk-conv")
}

// A bead the refinery is assigned whose changed head carries no marker while a
// human gate and a conversation hold it, as one the refinery parked behind a
// gate of its own after it took the head, gets the marker in one write, and
// once the gate closes with the conversation still open, the next run wakes
// the refinery for it. A run after the hand-over reads nothing of the bead, which
// the refinery can take, since the hand-over is made.
func TestAChangedHeadAnotherWaitHoldsWithNoMarkerGetsTheMarker(t *testing.T) {
	d := newHanding(t)
	d.conversation(t, "open", "human", "")
	d.gate(t, "tk-gate", "refinery-gate-cut-short")
	d.store.List(bead, "tk-conv", "tk-gate")
	d.pr.Facts.HeadRefOid = other
	d.refresh(t)
	d.edit(t, func(b *fake.Bead) {
		b.Status, b.Assignee = "open", boundRefinery
		b.Metadata["merge_result"] = record.HeadChanged
		b.Metadata["observed_pr_head_sha"] = other
		b.Metadata["existing_pr"] = prURL
		delete(b.Metadata, "pr_reconcile_pending")
	})
	o := d.run(t)
	is(t, o, pr.ActRequeued)
	says(t, o, "keeps the marker", "wait tk-gate holds the bead")
	if ws := d.runWrites(); len(ws) != 1 || !slices.Contains(ws[0].Args, "pr_reconcile_pending=true") ||
		slices.ContainsFunc(ws[0].Args, func(a string) bool { return strings.HasPrefix(a, "--assignee=") }) {
		t.Fatalf("the run wrote %+v, want the one write that sets the marker", ws)
	}
	d.wokeNone(t)

	d.clear(t, "tk-gate", "2026-11-12T09:30:00Z")
	d.store.List(bead, "tk-conv")
	o = d.run(t)
	is(t, o, pr.ActSettled)
	says(t, o, "only conversation tk-conv holds the bead, so the refinery was woken and nudged")
	d.wokeOnce(t, "tk-conv")
	meta(t, d.row(t), map[string]string{"pr_reconcile_pending": "<absent>"})
	if out := d.reconcile(t, pr.Options{}); len(out) != 0 {
		t.Fatalf("a run after the hand-over decided %+v", out)
	}
	d.wokeOnce(t, "tk-conv")
}
