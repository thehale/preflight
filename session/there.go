// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package session

import (
	"os"

	"github.com/thehale/preflight/internal/process"
	"github.com/thehale/preflight/internal/remote"
	"github.com/thehale/preflight/internal/run"
	"github.com/thehale/preflight/internal/terminal"
	"github.com/thehale/preflight/internal/transcript"
	"github.com/thehale/preflight/machine"
)

type there struct {
	machine.Machine
}

func (t there) check(s *Session, check *run.Check, stop *process.Stop) int {
	return t.run(s, &check.Entry, stop, func(far remote.Checkout) int {
		return transcript.Run(s.dir, far.Check(check.Detail), stop)
	})
}

func (t there) run(s *Session, row *run.Entry, stop *process.Stop, work func(far remote.Checkout) int) int {
	log := func() (*os.File, error) { return os.Create(row.SetupLog()) }
	setup := remote.Setup{Command: t.Setup(), Log: log, Depth: row.Depth, Display: terminal.Of(s.dir)}
	return remote.Run(t.Destination(), setup, stop, work)
}

func (t there) group(s *Session, group *run.Group, stop *process.Stop) int {
	return t.run(s, &group.Entry, stop, func(far remote.Checkout) int { return join(s, far, group, stop) })
}

func join(s *Session, far remote.Checkout, group *run.Group, stop *process.Stop) int {
	display := terminal.Of(s.dir)
	stub := run.NewStub(s.dir, group, display.Columns, display.Color)

	code := process.Run(far.Join(stub), stop)
	fetchErr := far.Fetch(stub, group.Dir, stop)
	process.Complain(fetchErr)
	return process.Outcome(code, fetchErr)
}
