// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package session

import (
	"fmt"

	"github.com/thehale/preflight/internal/report"
	"github.com/thehale/preflight/internal/run"
)

func summarize(finished run.Run, rows run.Rows, code int) int {
	if len(rows) > 0 {
		fmt.Print(report.Summary(finished, rows, code))
	}
	return exit(rows, code)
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
