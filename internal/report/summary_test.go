// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package report_test

import (
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/thehale/preflight/internal/report"
	"github.com/thehale/preflight/internal/run"
)

var colors = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func TestSummaryIndentsNestedRowsAndKeepsEachToOneLine(t *testing.T) {
	inner := &run.Skip{Entry: run.Entry{Result: &run.Result{}, Depth: 1, Name: "Inner", Detail: "one\ntwo"}}
	outer := &run.Group{Entry: run.Entry{Result: &run.Result{Took: 1234 * time.Millisecond}, Name: "Outer"}, Rows: run.Rows{inner}}

	summary := colors.ReplaceAllString(report.Summary(run.Run{Started: time.Now()}, run.Rows{outer}, 0), "")
	for _, want := range []string{"SKIP 0 Outer  (1.23s)\n", "SKIP -   Inner one two (-)\n"} {
		if !strings.Contains(summary, want) {
			t.Errorf("summary lacks %q:\n%s", want, summary)
		}
	}
}
