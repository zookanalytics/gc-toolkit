package gascity

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

// A declaration is the one object Gas City's decoder takes: a known outcome,
// a reason and the scopes left, with no field it does not know and nothing
// after it (DecodeExecOutcome in gascity's internal/orders/exec_outcome.go at
// upstream main 853f0cccdb92). Outside an order's run there is no file and
// nothing is written.
func TestADeclarationIsTheObjectGasCitysDecoderTakes(t *testing.T) {
	file := filepath.Join(t.TempDir(), "outcome")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(OutcomeFile, file)
	want := Outcome{Outcome: Partial, Reason: "the pass reached its deadline", Scopes: []OutcomeScope{{Scope: "tk-aaa", Reason: "owes 2 runs"}}}
	if err := Declare(want); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var got Outcome
	if err := dec.Decode(&got); err != nil {
		t.Fatalf("the declaration %s: %v", raw, err)
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		t.Errorf("the declaration %s has data after its object", raw)
	}
	if got.Outcome != want.Outcome || got.Reason != want.Reason || len(got.Scopes) != 1 || got.Scopes[0] != want.Scopes[0] {
		t.Errorf("the declaration = %+v, want %+v", got, want)
	}
	if err := Declare(Outcome{Outcome: Skipped, Reason: "another pass holds the lock"}); err != nil {
		t.Fatal(err)
	}
	if raw, _ := os.ReadFile(file); string(raw) != `{"outcome":"skipped","reason":"another pass holds the lock","scopes":[]}` {
		t.Errorf("a skip with no scopes = %s", raw)
	}
	if err := Declare(Outcome{Outcome: "done"}); err == nil {
		t.Error("an outcome Gas City's decoder refuses was declared")
	}
	t.Setenv(OutcomeFile, "")
	if err := Declare(want); err != nil {
		t.Errorf("a declaration outside an order's run = %v, want nothing written", err)
	}
}
