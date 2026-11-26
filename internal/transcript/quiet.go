// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package transcript

import (
	"fmt"
	"io"

	"github.com/thehale/preflight/internal/terminal"
)

func Quiet(printed io.Reader, log io.Writer, display terminal.Display, notes io.Writer, note string) error {
	if display.Live() {
		return Spin(printed, log, display, func() string { return "" })
	} else {
		_, _ = fmt.Fprintln(notes, note)
		_, err := io.Copy(log, printed)
		return err
	}
}
