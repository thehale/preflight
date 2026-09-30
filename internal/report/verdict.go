// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package report

import (
	"fmt"

	"github.com/thehale/preflight/internal/run"
)

func Verdict(rows run.Rows, code int) []string {
	sentences := []string{}
	if code != 0 {
		sentences = append(sentences, fmt.Sprintf("The script stopped early, with exit code %d.", code))
	}
	return append(sentences, closing(rows, code)...)
}

func closing(rows run.Rows, code int) []string {
	switch {
	case rows.Any(run.Failed):
		return []string{"Some checks failed. Please review the summary above."}
	case code != 0:
		return []string{}
	default:
		return []string{"All checks passed successfully!"}
	}
}
