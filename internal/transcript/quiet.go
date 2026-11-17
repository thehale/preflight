// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package transcript

import (
	"io"

	"github.com/thehale/preflight/internal/report"
	"github.com/thehale/preflight/internal/terminal"
)

func Quiet(printed io.Reader, log io.Writer, depth int, display terminal.Display, note string) error {
	if display.Live() {
		return Spin(printed, log, depth, display)
	} else {
		display.Print(report.Note(depth, note) + "\n")
		_, err := io.Copy(log, printed)
		return err
	}
}
