// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package report

import (
	"fmt"

	"github.com/thehale/preflight/internal/run"
)

func Heading(row run.Row) string {
	return fmt.Sprintf("\n%s %s %s\n\n", yellow("==>"), blue(row.Base().Title()), grey(row.Heading()))
}

func FittedNote(width int, text string) string {
	return grey(truncate(text, width-1))
}

func truncate(text string, width int) string {
	runes := []rune(text)
	return string(runes[:max(0, min(len(runes), width))])
}
