// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package transcript

import (
	"io"
	"os"
)

func Show(log string, to io.Writer) error {
	printed, err := os.ReadFile(log)
	_, _ = to.Write(printed)
	return err
}
