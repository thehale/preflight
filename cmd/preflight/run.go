// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"github.com/thehale/preflight/internal/collect"
	"github.com/thehale/preflight/internal/process"
	"github.com/thehale/preflight/internal/run"
	"github.com/thehale/preflight/internal/runner"
)

func runFile(args []string) (int, error) {
	if len(args) == 0 {
		return 2, errUsage
	} else {
		settings := run.Settings(args[0], args[1:])
		return runner.Start(settings, func(group string, stop *process.Stop) int {
			return process.Run(collect.Bash(group, args...), stop)
		}, nil), nil
	}
}
