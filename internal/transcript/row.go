// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package transcript

import (
	"fmt"

	"github.com/thehale/preflight/internal/report"
	"github.com/thehale/preflight/internal/run"
	"github.com/thehale/preflight/internal/terminal"
)

func Begin(session string, row run.Row) error {
	err := run.Begin(session, row)
	terminal.Of(session).Print(report.Heading(row))
	return err
}

func End(session string, code int) error {
	row, err := run.End(session, code)
	check, isCheck := row.(*run.Check)
	checkFailed := err == nil && isCheck && check.Status() == run.Failed

	if checkFailed && terminal.Of(session).Live() {
		return Show(check.Log())
	} else {
		return err
	}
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
