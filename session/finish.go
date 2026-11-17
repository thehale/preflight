// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package session

import (
	"github.com/thehale/preflight/internal/report"
	"github.com/thehale/preflight/internal/run"
	"github.com/thehale/preflight/internal/terminal"
)

func summarize(finished run.Run, rows run.Rows, code int) int {
	if len(rows) > 0 {
		terminal.Of(finished.Dir).Print(report.Summary(finished, rows, code))
	}
	if finished.SkipsAreFailures {
		return strict(rows, exit(rows, code))
	} else {
		return exit(rows, code)
	}
}

func strict(rows run.Rows, code int) int {
	if code == 0 && rows.Any(run.Skipped) {
		return 1
	} else {
		return code
	}
}

func exit(rows run.Rows, code int) int {
	switch {
	case code != 0:
		return code
	case rows.Any(run.Failed):
		return 1
	default:
		return 0
	}
}
