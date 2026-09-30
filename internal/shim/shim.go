// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package shim

import (
	_ "embed"

	"github.com/thehale/preflight/internal/process"
)

//go:embed shim.bash
var functions string

func For(session string, args []string) string {
	return "export PREFLIGHT_SESSION=" + process.Quote(session) + "\nunset PREFLIGHT_GROUP\nset -- " + process.Quote(args...) + "\n" + functions
}
