// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package transcript

import (
	"errors"
	"io"
	"os"

	"github.com/thehale/preflight/internal/run"
	"github.com/thehale/preflight/internal/terminal"
)

func Capture(session string, printed io.Reader) error {
	row, err := run.Open(session)
	if err == nil {
		return record(session, row.Base(), printed)
	} else {
		return err
	}
}

func record(session string, row *run.Entry, printed io.Reader) error {
	log, err := os.Create(row.Log())
	if err == nil {
		return errors.Join(render(session, row, printed, log), log.Close())
	} else {
		return err
	}
}

func render(session string, row *run.Entry, printed io.Reader, log io.Writer) error {
	if display := terminal.Of(session); display.Live() {
		return Spin(printed, os.Stdout, log, row.Depth, display.Columns)
	} else {
		_, err := io.Copy(io.MultiWriter(os.Stdout, log), printed)
		return err
	}
}
