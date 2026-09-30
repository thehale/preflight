// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package session

import (
	"os"

	"github.com/thehale/preflight/internal/process"
	"github.com/thehale/preflight/internal/run"
	"github.com/thehale/preflight/internal/transcript"
)

type place interface {
	check(s *Session, check *run.Check, stop *process.Stop) int
	group(s *Session, group *run.Group, stop *process.Stop) int
}

type here struct{}

func (here) check(s *Session, check *run.Check, stop *process.Stop) int {
	return transcript.Run(s.dir, process.Bash(check.Detail), stop)
}

func (here) group(s *Session, group *run.Group, stop *process.Stop) int {
	shell := process.Bash(group.Detail)
	shell.Env = append(os.Environ(), "PREFLIGHT_SESSION="+s.dir, "PREFLIGHT_GROUP="+group.Token)
	return process.Run(shell, stop)
}
