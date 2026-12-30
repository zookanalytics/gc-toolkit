package gitleaks

import (
	"slices"
	"testing"
)

// The report is as gitleaks 8.30.1 wrote it for a scan of a directory holding a
// task.txt whose second line held a GitHub token, its fields that name the
// secret redacted and its paths moved under /tmp/scan/s.
const report = `[
 {
  "RuleID": "github-pat",
  "Description": "Uncovered a GitHub Personal Access Token, potentially leading to unauthorized repository access and sensitive content exposure.",
  "StartLine": 2,
  "EndLine": 2,
  "StartColumn": 18,
  "EndColumn": 57,
  "Match": "REDACTED",
  "Secret": "REDACTED",
  "File": "/tmp/scan/s/task.txt",
  "SymlinkFile": "",
  "Commit": "",
  "Entropy": 4.871928,
  "Author": "",
  "Email": "",
  "Date": "",
  "Message": "",
  "Tags": [],
  "Fingerprint": "/tmp/scan/s/task.txt:github-pat:2"
 }
]`

func TestParseReadsEachFindingRelativeToTheDirectory(t *testing.T) {
	got, err := parse([]byte(report), "/tmp/scan/s")
	if err != nil {
		t.Fatal(err)
	}
	if want := []Finding{{File: "task.txt", Line: 2, Rule: "github-pat"}}; !slices.Equal(got, want) {
		t.Fatalf("findings = %+v, want %+v", got, want)
	}
	if got, err := parse([]byte("[]"), "/tmp/scan/s"); err != nil || len(got) != 0 {
		t.Fatalf("an empty report read as %+v, %v", got, err)
	}
	for _, bad := range []string{"", "{", `[{"File":"/tmp/scan/s/task.txt","StartLine":0,"RuleID":"x"}]`, `[{"File":"/tmp/scan/s/task.txt","StartLine":3}]`} {
		if got, err := parse([]byte(bad), "/tmp/scan/s"); err == nil {
			t.Errorf("the report %q read as %+v", bad, got)
		}
	}
}
