// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package report

import "github.com/thehale/preflight/internal/run"

func Verdict(rows run.Rows, skipsAreFailures bool) string {
	switch {
	case rows.Any(run.Stopped):
		return "Ctrl-C stopped the run, so the rows marked STOP did not finish."
	case rows.Any(run.Failed):
		return "Some checks failed. Please review the summary above."
	case !rows.Any(run.Skipped):
		return "All checks passed successfully!"
	case skipsAreFailures:
		return "Skips count as failures here, so the rows marked SKIP fail this run. Either this machine is missing something it should have, or the check asked the wrong question."
	default:
		return "No checks failed. This machine could not run the ones marked SKIP."
	}
}
