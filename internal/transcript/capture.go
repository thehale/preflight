// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package transcript

import (
	"errors"
	"io"
	"os"

	"github.com/thehale/preflight/internal/run"
)

func Capture(session string, printed io.Reader) error {
	row, err := run.Open(session)
	if err == nil {
		return record(row.Base(), printed)
	} else {
		return err
	}
}

func record(row *run.Entry, printed io.Reader) error {
	log, err := os.Create(row.Log())
	if err == nil {
		return errors.Join(render(printed, log), log.Close())
	} else {
		return err
	}
}

func render(printed io.Reader, log io.Writer) error {
	_, err := io.Copy(io.MultiWriter(os.Stdout, log), printed)
	return err
}
