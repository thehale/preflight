// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package report_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/thehale/preflight/internal/report"
	"github.com/thehale/preflight/internal/run"
)

var (
	passed  = &run.Check{Entry: run.Entry{Result: &run.Result{}}}
	failed  = &run.Check{Entry: run.Entry{Result: &run.Result{Code: 1}}}
	skipped = &run.Skip{Entry: run.Entry{Result: &run.Result{}}}
)

func TestVerdict(t *testing.T) {
	cases := []struct {
		name             string
		rows             run.Rows
		code             int
		skipsAreFailures bool
		says             string
	}{
		{"everything passed", run.Rows{passed}, 0, false, "All checks passed"},
		{"a check failed", run.Rows{failed, passed}, 0, false, "Some checks failed"},
		{"a check was skipped", run.Rows{passed, skipped}, 0, false, "could not run the ones marked SKIP"},
		{"a skip where skips are failures", run.Rows{passed, skipped}, 0, true, "Skips count as failures"},
		{"nothing skipped where skips are failures", run.Rows{passed}, 0, true, "All checks passed"},
		{"a failure where skips are failures", run.Rows{failed, skipped}, 0, true, "Some checks failed"},
		{"the script stopped early", run.Rows{passed}, 9, false, "stopped early, with exit code 9"},
	}

	for _, c := range cases {
		said := strings.Join(report.Verdict(c.rows, c.code, c.skipsAreFailures), " ")
		if !strings.Contains(said, c.says) {
			t.Errorf("%s: Verdict says %q, want it to say %q", c.name, said, c.says)
		}
	}
}

func TestVerdictClaimsNoPassForAScriptThatStopped(t *testing.T) {
	skipsArePasses := false
	said := report.Verdict(run.Rows{passed}, 9, skipsArePasses)
	if slices.ContainsFunc(said, func(sentence string) bool { return strings.Contains(sentence, "passed") }) {
		t.Errorf("Verdict = %q, want no claim that checks passed", said)
	}
}
