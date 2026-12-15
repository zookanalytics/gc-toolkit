package prstatus

import (
	"regexp"
	"slices"
	"testing"
)

// Each label the writer names is one IsLabel keeps, with a colour of six hex
// digits and a description within GitHub's 100 characters, as GitHub holds a
// label.
func TestTheDefinedLabelsAreOnesGitHubHolds(t *testing.T) {
	sixHex := regexp.MustCompile(`^[0-9A-Fa-f]{6}$`)
	for _, l := range Defined() {
		if !IsLabel(l.Name) {
			t.Errorf("IsLabel(%q) = false for a label the writer names", l.Name)
		}
		if !sixHex.MatchString(l.Color) {
			t.Errorf("%q is coloured %q, which is not six hex digits", l.Name, l.Color)
		}
		if l.Description == "" || len(l.Description) > 100 {
			t.Errorf("%q is described as %q, which GitHub does not hold", l.Name, l.Description)
		}
	}
}

func TestLabels(t *testing.T) {
	if got, want := Labels(NeedsAttention, []Hold{HeldGate, HeldBlocked}),
		[]string{"status: needs-attention", "held: gate", "held: blocked"}; !slices.Equal(got, want) {
		t.Fatalf("Labels = %q, want %q", got, want)
	}
	if got, want := Labels(Merging, nil), []string{"status: merging"}; !slices.Equal(got, want) {
		t.Fatalf("Labels = %q, want %q", got, want)
	}
}

// IsLabel keeps a label the writer would take off, one under either prefix
// whatever its value, and nothing else.
func TestIsLabel(t *testing.T) {
	for name, want := range map[string]bool{
		"status: working": true, "status: shipped": true, "held: you": true,
		"bug": false, "needs status: working": false, "Status: working": false, "status:working": false,
	} {
		if got := IsLabel(name); got != want {
			t.Errorf("IsLabel(%q) = %v, want %v", name, got, want)
		}
	}
}
