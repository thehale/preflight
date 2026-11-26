// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"github.com/thehale/preflight/internal/collect"
	"github.com/thehale/preflight/internal/process"
	"github.com/thehale/preflight/internal/runner"
)

var far = command{"__far", "preflight __far DIR COMMAND", runFarGroup}

func runFarGroup(args []string) (int, error) {
	if err := exactly(args, 2); err == nil {
		return runner.Far(args[0], func(group string, stop *process.Stop) int {
			return process.Run(collect.Bash(group, "-e", "-c", args[1]), stop)
		}), nil
	} else {
		return 2, err
	}
}
