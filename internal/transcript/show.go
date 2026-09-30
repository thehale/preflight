// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package transcript

import (
	"fmt"
	"os"
)

func Show(log string) error {
	printed, err := os.ReadFile(log)
	fmt.Print(string(printed))
	return err
}
