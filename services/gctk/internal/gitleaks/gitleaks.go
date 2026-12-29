// Package gitleaks is the adapter for gitleaks, the secret scanner, which
// finds a secret by the forms of the keys and tokens of the services its
// default rules know. It runs gitleaks through `go run` at the version Module
// pins, outside gctk's own build, so the scanner's modules stay out of every
// gctk binary while a scan, which runs before a lesson's scenario is pushed,
// pays for them alone. The first scan on a host builds gitleaks into Go's
// cache, and a scan after it starts in seconds.
package gitleaks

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

// Module is gitleaks at the version a scan runs.
const Module = "github.com/zricethezav/gitleaks/v8@v8.30.1"

// Finding is a secret gitleaks found: the file, the line it starts on, and the
// rule that found it. It never holds the secret.
type Finding struct {
	File string
	Line int
	Rule string
}

// Scan runs gitleaks' default rules over each file under dir and returns each
// finding, with File relative to dir. A scan that did not run, or whose report
// does not read, returns an error.
func Scan(dir string) ([]Finding, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	report, err := os.CreateTemp("", "gitleaks-*.json")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.Remove(report.Name()) }()
	if err := report.Close(); err != nil {
		return nil, err
	}
	var stderr bytes.Buffer
	cmd := exec.Command("go", "run", Module, "dir", "--no-banner", "--no-color", "--redact",
		"--log-level", "error", "--report-format", "json", "--report-path", report.Name(), "--exit-code", "0", abs)
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if msg := strings.TrimSpace(stderr.String()); errors.As(err, &ee) && msg != "" {
			return nil, fmt.Errorf("gitleaks: %s", msg)
		}
		return nil, fmt.Errorf("gitleaks did not run: %w", err)
	}
	raw, err := os.ReadFile(report.Name())
	if err != nil {
		return nil, err
	}
	return parse(raw, abs)
}

// parse reads a gitleaks JSON report of a scan of dir.
func parse(raw []byte, dir string) ([]Finding, error) {
	var rows []struct {
		File      string
		StartLine int
		RuleID    string
	}
	if err := json.Unmarshal(raw, &rows); err != nil {
		return nil, fmt.Errorf("gitleaks' report does not read: %w", err)
	}
	out := make([]Finding, 0, len(rows))
	for _, r := range rows {
		rel, err := filepath.Rel(dir, r.File)
		if err != nil || r.RuleID == "" || r.StartLine < 1 {
			return nil, fmt.Errorf("gitleaks' report holds a finding it does not name in full: %+v", r)
		}
		out = append(out, Finding{File: rel, Line: r.StartLine, Rule: r.RuleID})
	}
	return out, nil
}
