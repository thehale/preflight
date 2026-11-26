// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package runner

import (
	"github.com/thehale/preflight/internal/collect"
	"github.com/thehale/preflight/internal/process"
	"github.com/thehale/preflight/internal/run"
)

type Collect func(group string, stop *process.Stop) int

func Start(settings run.Run, gather Collect, funcs Funcs) int {
	if group := collect.Current(); group == "" {
		return begin(settings, gather, funcs)
	} else {
		return collectOnly(group, gather)
	}
}

func begin(settings run.Run, gather Collect, funcs Funcs) int {
	root, err := run.Create(settings)
	if err == nil {
		err = collect.WritePrelude(root)
	}
	if err == nil {
		return runTop(root, gather, funcs)
	} else {
		process.Complain(err)
		return 1
	}
}

func Far(root string, gather Collect) int {
	if err := collect.WritePrelude(root); err == nil {
		rows, code, stop := perform(root, gather, nil)
		stop.Rethrow()
		if code == 0 && failed(rows) {
			return 1
		} else {
			return code
		}
	} else {
		process.Complain(err)
		return 1
	}
}

func collectOnly(group string, gather Collect) int {
	stop := process.Listen()
	defer stop.Rethrow()
	return gather(group, stop)
}
