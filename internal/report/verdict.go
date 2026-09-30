// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package report

import (
	"fmt"

	"github.com/thehale/preflight/internal/run"
)

func Verdict(rows run.Rows, code int, skipsAreFailures bool) []string {
	sentences := []string{}
	if code != 0 {
		sentences = append(sentences, fmt.Sprintf("The script stopped early, with exit code %d.", code))
	}
	return append(sentences, closing(rows, code, skipsAreFailures)...)
}

func closing(rows run.Rows, code int, skipsAreFailures bool) []string {
	switch {
	case rows.Any(run.Failed):
		return []string{"Some checks failed. Please review the summary above."}
	case code != 0:
		return []string{}
	case !rows.Any(run.Skipped):
		return []string{"All checks passed successfully!"}
	case skipsAreFailures:
		return []string{"Skips count as failures here, so the rows marked SKIP fail this run. Either this machine is missing something it should have, or the check asked the wrong question."}
	default:
		return []string{"No checks failed. This machine could not run the ones marked SKIP."}
	}
}
