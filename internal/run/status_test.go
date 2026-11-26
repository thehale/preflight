// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package run_test

import (
	"testing"

	"github.com/thehale/preflight/internal/run"
)

var (
	passed  = &run.Check{Entry: run.Entry{Result: &run.Result{}}}
	failed  = &run.Check{Entry: run.Entry{Result: &run.Result{Code: 1}}}
	running = &run.Check{}
	skipped = &run.Skip{Entry: run.Entry{Result: &run.Result{}}}
	stopped = &run.Check{Entry: run.Entry{Result: &run.Result{Code: 130, Stopped: true}}}
)

func TestStatus(t *testing.T) {
	cases := []struct {
		name string
		row  run.Row
		want run.Status
	}{
		{"a check that exited 0", passed, run.Passed},
		{"a check that exited 1", failed, run.Failed},
		{"a check that never ended", running, run.Failed},
		{"a skip", skipped, run.Skipped},
		{"an empty group", grouped(), run.Passed},
		{"a group that only skipped", grouped(skipped, grouped(skipped)), run.Skipped},
		{"a group that ran something", grouped(skipped, passed), run.Passed},
		{"a group holding a failure", grouped(passed, grouped(failed)), run.Failed},
		{"a check Ctrl-C stopped", stopped, run.Stopped},
		{"a group holding a stopped check", grouped(passed, stopped), run.Stopped},
		{"a group holding a failure beside a stopped check", grouped(failed, stopped), run.Failed},
		{"a group whose script exited 9", &run.Group{Entry: run.Entry{Result: &run.Result{Code: 9}}}, run.Failed},
	}

	for _, c := range cases {
		if got := c.row.Status(); got != c.want {
			t.Errorf("%s: Status() = %s, want %s", c.name, got, c.want)
		}
	}
}

func grouped(rows ...run.Row) run.Row {
	return &run.Group{Entry: run.Entry{Result: &run.Result{}}, Rows: rows}
}
