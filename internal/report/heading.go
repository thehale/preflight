// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package report

import (
	"fmt"

	"github.com/thehale/preflight/internal/run"
)

func Heading(row run.Row) string {
	base := row.Base()
	return fmt.Sprintf("\n%s %s %s\n\n", yellow("==>"), blue(base.Name), grey(row.Heading()))
}
