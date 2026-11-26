// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package report_test

import (
	"strings"
	"testing"
	"time"

	"github.com/thehale/preflight/internal/report"
	"github.com/thehale/preflight/internal/run"
	"github.com/thehale/preflight/internal/terminal"
)

func TestSummaryIndentsNestedRowsAndKeepsEachToOneLine(t *testing.T) {
	inner := &run.Skip{Entry: run.Entry{Result: &run.Result{}, Depth: 1, Name: "Inner", Detail: "one\ntwo"}}
	outer := &run.Group{Entry: run.Entry{Result: &run.Result{Took: 1234 * time.Millisecond}, Name: "Outer"}, Rows: run.Rows{inner}}

	summary := terminal.Plain(report.Summary(run.Run{Started: time.Now(), Title: "bin/ci"}, run.Rows{outer}))
	for _, want := range []string{"==> bin/ci: Summary <==", "SKIP 0 Outer (1.23s)\n", "SKIP -   Inner one two (-)\n"} {
		if !strings.Contains(summary, want) {
			t.Errorf("summary lacks %q:\n%s", want, summary)
		}
	}
}

func TestSummaryPaintsStopRedAsItPaintsFail(t *testing.T) {
	stopped := &run.Check{Entry: run.Entry{Result: &run.Result{Code: 130, Stopped: true}, Name: "Slow"}}
	failed := &run.Check{Entry: run.Entry{Result: &run.Result{Code: 1}, Name: "Broken"}}

	summary := report.Summary(run.Run{Started: time.Now(), Title: "bin/ci"}, run.Rows{stopped, failed})
	for _, want := range []string{"\x1b[31mSTOP\x1b[0m 130 ", "\x1b[31mFAIL\x1b[0m 1 "} {
		if !strings.Contains(summary, want) {
			t.Errorf("summary lacks %q:\n%q", want, summary)
		}
	}
}
