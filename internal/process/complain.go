// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package process

import (
	"fmt"
	"os"
)

func Complain(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "preflight:", err)
	}
}
