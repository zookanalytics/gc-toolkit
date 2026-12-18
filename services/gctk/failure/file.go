package failure

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/zookanalytics/gc-toolkit/services/gctk/arm/record"
	"github.com/zookanalytics/gc-toolkit/services/gctk/disposition"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

// TitleMax is the most characters a tracker's title holds. `bd create` refuses
// a title over 500 bytes. The key is never cut, and a summary is cut at a word
// boundary so the whole title stays within this.
const TitleMax = 200

// LockWait is how long a filing waits for the store's filing lock. A filer
// holds it for one lookup and one create, which take seconds.
const LockWait = 60 * time.Second

// LockFile is the filing lock's file, in the store's own .beads directory, the
// one path every caller of that store names.
const LockFile = "preexisting-failure.lock"

// lockPoll is how often a filing that waits tries the lock again.
const lockPoll = 200 * time.Millisecond

// armReason is why a filing arms the tracker it files.
const armReason = "the tracker of a failure already red on a base branch, which goes to be fixed when it is filed"

// ErrUsage marks a filing refused for what its caller passed, before any read
// or write.
var ErrUsage = errors.New("usage")

// Filer files the trackers of one store. Ledger reads and writes that store,
// whose .beads directory is Store, and Walk reads each bead on a closed
// tracker's chain from the store that holds it (Find). Target is the pool or
// agent a start sends a tracker it files to, its rig's default sling target,
// asked only when a tracker is to be filed. Actor is who the arm names as
// having armed the tracker, and Now the clock its arm time is read from. Wait is
// how long a filing waits for the store's filing lock, LockWait when zero.
type Filer struct {
	Ledger, Walk *ledger.Ledger
	Store        string
	Target       func() (string, error)
	Actor        string
	Now          func() time.Time
	Wait         time.Duration
}

// Filed is what a filing did. ID is the tracker it answers with: the one it
// filed, or the bead that already tracks the key, which it neither files nor
// arms, since that bead was armed when it was filed, or someone holds it, works
// it or has it wait, and a second dispatch would step past them. Via is the
// closed tracker whose chain reached a bead it found. Said is each line it says
// of its own, for its caller to show.
type Filed struct {
	ID, Via string
	New     bool
	Said    []string
}

// File files the key's tracker: a P1 bug titled `Pre-existing failure: <key>`,
// with summary after the key and message, the failure's evidence, as its body.
// The key is stamped in the create, and so is the arm, so the tracker lands
// whole or not at all and is sent to be fixed with no write after it. When a
// bead already tracks the key, as Find reads it, File files nothing and answers
// with that bead.
//
// Two filers can meet one red at once, such as two gates, or a gate and the
// actions-track order. So File holds the store's filing lock from its lookup
// until its create has answered, and the filer that comes second waits for the
// lock, then finds the tracker the first one filed. A lookup that does not read
// files nothing, since an unread store is not proof the tracker is missing.
func (f *Filer) File(key, summary, message string) (Filed, error) {
	var out Filed
	if err := Check(key, summary, message); err != nil {
		return out, err
	}
	summary = oneLine(summary)
	release, err := f.lock()
	if err != nil {
		return out, fmt.Errorf("could not take the store's filing lock (%v); filing nothing, so the next filer to meet the red files it", err)
	}
	defer release()
	t, err := Find(f.Ledger, f.Walk, key)
	if err != nil {
		return out, fmt.Errorf("the lookup for '%s' could not read the store (%v); filing nothing, since an unread store is not proof the tracker is missing", key, err)
	}
	if t.Warning != "" {
		out.Said = append(out.Said, t.Warning)
	}
	if t.By != "" {
		out.ID, out.Via = t.By, t.Via
		if t.Via != "" {
			out.Said = append(out.Said, fmt.Sprintf("'%s' is tracked by %s, the live bead its closed tracker %s moved the failure to; filed nothing", key, t.By, t.Via))
		} else {
			out.Said = append(out.Said, fmt.Sprintf("'%s' is already tracked as %s; filed nothing", key, t.By))
		}
		return out, nil
	}

	target, err := f.target()
	if err != nil {
		return out, fmt.Errorf("no target to arm the tracker of '%s' for (%v), so nothing could send it; filing nothing", key, err)
	}
	filing := f.Ledger.File(title(key, summary), "bug")
	filing.Priority(1)
	filing.Description(message + "\n\n## Tracking\n\nEvery gate that meets this failure finds this bead by its `failure_key` metadata, `" + key +
		"`, and confirms on it instead of filing another. A retitle leaves that key in place, so the title can be changed to name the fix.")
	stamp.Set(filing, key)
	record.File(filing, target, armReason, f.Actor, record.ArmedAt(f.Now()))
	id, err := f.Ledger.Create(filing)
	if err != nil {
		// The create can have filed the bead and answered with no id, and a
		// blind retry would file the duplicate. The stamp and the arm rode the
		// create, so the bead is found instead, armed.
		live, ferr := trackers(f.Ledger, key, disposition.OpenStatuses()...)
		switch {
		case ferr != nil:
			return out, fmt.Errorf("the create of '%s''s tracker answered with an error (%v), and the lookup that would find what it filed did not read (%v), so whether it filed one is unknown", key, err, ferr)
		case len(live) == 0:
			return out, fmt.Errorf("the create filed nothing for '%s': %v", key, err)
		}
		id = live[0].ID
		out.Said = append(out.Said, fmt.Sprintf("the create answered with no id (%v), but the tracker exists as %s", err, id))
	}
	out.ID, out.New = id, true
	out.Said = append(out.Said, fmt.Sprintf("filed %s armed for %s, so the deferred-dispatch order sends it to be fixed", id, target))
	return out, nil
}

// Check refuses a filing for what its caller passed, with an error that is
// ErrUsage: a key Keys could not have derived, no evidence, or a summary that
// still carries a <placeholder>. File checks first, and a caller checks before
// it reads anything.
func Check(key, summary, message string) error {
	if !(Keys{}).Valid(key) {
		return fmt.Errorf("%w: '%s' is not a key gctk failure key derives; derive it with gctk failure key", ErrUsage, key)
	}
	// The evidence is what makes the bead workable: a title-only P1 cannot be
	// dispositioned, since nothing in it separates a host-load flake from a
	// real regression.
	if strings.TrimSpace(message) == "" {
		return fmt.Errorf("%w: --message is required: the failure's evidence is the tracker's body", ErrUsage)
	}
	if s := oneLine(summary); strings.Contains(s, "<") && strings.Contains(s[strings.Index(s, "<"):], ">") {
		return fmt.Errorf("%w: --summary still carries a <placeholder> (got '%s')", ErrUsage, s)
	}
	return nil
}

// title is the title of the key's tracker: `Pre-existing failure: <key>`, then
// the summary after a dash, cut at a word with an ellipsis where the whole
// title would pass TitleMax characters.
func title(key, summary string) string {
	head := "Pre-existing failure: " + key
	summary = oneLine(summary)
	if summary == "" {
		return head
	}
	room := TitleMax - utf8.RuneCountInString(head) - 4
	if room <= 0 {
		return head
	}
	if utf8.RuneCountInString(summary) > room {
		summary = string([]rune(summary)[:room])
		if i := strings.LastIndex(summary, " "); i >= 0 {
			summary = summary[:i]
		}
		summary += "…"
	}
	return head + " — " + summary
}

// target is the pool or agent a tracker this filing files is armed for.
func (f *Filer) target() (string, error) {
	if f.Target == nil {
		return "", errors.New("the filer names no way to read its rig's default sling target")
	}
	t, err := f.Target()
	if err == nil && strings.TrimSpace(t) == "" {
		err = errors.New("its rig names no default sling target")
	}
	return strings.TrimSpace(t), err
}

// oneLine is text on one line: each line break and tab read as a space, runs
// of spaces read as one, and a space at either end dropped.
func oneLine(text string) string {
	text = strings.NewReplacer("\n", " ", "\r", " ", "\t", " ").Replace(text)
	for strings.Contains(text, "  ") {
		text = strings.ReplaceAll(text, "  ", " ")
	}
	return strings.TrimSpace(text)
}

// lock takes the store's filing lock, a flock(2) on LockFile in the store's
// .beads directory, waiting up to Wait for a filer that holds it, and returns
// its release. The file stays when the lock is let go. The kernel releases the
// lock when its holder ends, however it ends, and Go opens the file
// close-on-exec, so no process a filing starts, such as a store server that
// outlives it, carries the lock.
func (f *Filer) lock() (func(), error) {
	if f.Store == "" {
		return nil, errors.New("no store directory was named")
	}
	if st, err := os.Stat(f.Store); err != nil || !st.IsDir() {
		return nil, fmt.Errorf("the store directory %s is not a directory", f.Store)
	}
	path := filepath.Join(f.Store, LockFile)
	file, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return nil, fmt.Errorf("cannot open %s: %v", path, err)
	}
	wait := f.Wait
	if wait == 0 {
		wait = LockWait
	}
	deadline := time.Now().Add(wait)
	for {
		err = syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			return func() {
				_ = syscall.Flock(int(file.Fd()), syscall.LOCK_UN)
				_ = file.Close()
			}, nil
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) && !errors.Is(err, syscall.EINTR) {
			_ = file.Close()
			return nil, fmt.Errorf("cannot lock %s: %v", path, err)
		}
		if !time.Now().Before(deadline) {
			_ = file.Close()
			return nil, fmt.Errorf("another filer held %s for %s", path, wait)
		}
		time.Sleep(lockPoll)
	}
}
