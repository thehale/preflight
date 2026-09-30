// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package session

import (
	"testing"

	"github.com/thehale/preflight/internal/run"
)

var (
	passed  = &run.Check{Entry: run.Entry{Result: &run.Result{}}}
	failed  = &run.Check{Entry: run.Entry{Result: &run.Result{Code: 1}}}
	skipped = &run.Skip{Entry: run.Entry{Result: &run.Result{}}}
)

func TestExit(t *testing.T) {
	cases := []struct {
		name string
		rows run.Rows
		code int
		exit int
	}{
		{"everything passed", run.Rows{passed}, 0, 0},
		{"a check failed", run.Rows{failed, passed}, 0, 1},
		{"a check was skipped", run.Rows{passed, skipped}, 0, 0},
		{"the script stopped early", run.Rows{passed}, 9, 9},
	}

	for _, c := range cases {
		if code := exit(c.rows, c.code); code != c.exit {
			t.Errorf("%s: exit = %d, want %d", c.name, code, c.exit)
		}
	}
}

func TestStrictFailsASkip(t *testing.T) {
	cases := []struct {
		name string
		rows run.Rows
		code int
		exit int
	}{
		{"a skip", run.Rows{passed, skipped}, 0, 1},
		{"nothing skipped", run.Rows{passed}, 0, 0},
		{"a failure beside a skip", run.Rows{failed, skipped}, 1, 1},
		{"a script that stopped early beside a skip", run.Rows{skipped}, 9, 9},
	}

	for _, c := range cases {
		if code := strict(c.rows, c.code); code != c.exit {
			t.Errorf("%s: strict = %d, want %d", c.name, code, c.exit)
		}
	}
}
