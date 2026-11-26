// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package report_test

import (
	"strings"
	"testing"

	"github.com/thehale/preflight/internal/report"
	"github.com/thehale/preflight/internal/run"
)

var (
	passed  = &run.Check{Entry: run.Entry{Result: &run.Result{}}}
	failed  = &run.Check{Entry: run.Entry{Result: &run.Result{Code: 1}}}
	skipped = &run.Skip{Entry: run.Entry{Result: &run.Result{}}}
	stopped = &run.Check{Entry: run.Entry{Result: &run.Result{Code: 130, Stopped: true}}}
)

func TestVerdict(t *testing.T) {
	cases := []struct {
		name             string
		rows             run.Rows
		skipsAreFailures bool
		says             string
	}{
		{"everything passed", run.Rows{passed}, false, "All checks passed"},
		{"a check failed", run.Rows{failed, passed}, false, "Some checks failed"},
		{"a check was skipped", run.Rows{passed, skipped}, false, "could not run the ones marked SKIP"},
		{"a skip where skips are failures", run.Rows{passed, skipped}, true, "Skips count as failures"},
		{"nothing skipped where skips are failures", run.Rows{passed}, true, "All checks passed"},
		{"a failure where skips are failures", run.Rows{failed, skipped}, true, "Some checks failed"},
		{"a run Ctrl-C stopped", run.Rows{failed, stopped}, false, "Ctrl-C stopped the run"},
	}

	for _, c := range cases {
		if said := report.Verdict(c.rows, c.skipsAreFailures); !strings.Contains(said, c.says) {
			t.Errorf("%s: Verdict says %q, want it to say %q", c.name, said, c.says)
		}
	}
}
