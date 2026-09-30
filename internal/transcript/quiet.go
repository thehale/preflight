// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package transcript

import (
	"fmt"
	"io"
	"os"

	"github.com/thehale/preflight/internal/report"
	"github.com/thehale/preflight/internal/terminal"
)

func Quiet(printed io.Reader, log io.Writer, depth int, display terminal.Display, note string) error {
	if display.Live() {
		return Spin(printed, os.Stdout, log, depth, display.Columns)
	} else {
		fmt.Println(report.Note(depth, note))
		_, err := io.Copy(log, printed)
		return err
	}
}
