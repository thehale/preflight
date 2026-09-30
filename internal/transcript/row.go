// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package transcript

import (
	"fmt"

	"github.com/thehale/preflight/internal/report"
	"github.com/thehale/preflight/internal/run"
)

func Begin(session string, row run.Row) error {
	err := run.Begin(session, row)
	fmt.Print(report.Heading(row))
	return err
}

func End(session string, code int) error {
	_, err := run.End(session, code)
	return err
}

func Skip(session string, row *run.Skip) error {
	err := Begin(session, row)
	fmt.Println(row.Detail)

	if err == nil {
		return End(session, 0)
	} else {
		return err
	}
}
