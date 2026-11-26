// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package runner

import (
	"github.com/thehale/preflight/internal/process"
	"github.com/thehale/preflight/internal/remote"
	"github.com/thehale/preflight/internal/run"
)

type batch struct {
	settings run.Run
	funcs    Funcs
	stop     *process.Stop
	far      *remote.Visits
}
