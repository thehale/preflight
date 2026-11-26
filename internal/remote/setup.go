// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package remote

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"

	"github.com/thehale/preflight/internal/process"
	"github.com/thehale/preflight/internal/terminal"
	"github.com/thehale/preflight/internal/transcript"
)

type Setup struct {
	Command string
	Log     func() (*os.File, error)
	Notes   io.Writer
	terminal.Display
}

func (s Setup) run(far Checkout, stop *process.Stop) error {
	if s.Command == "" {
		return nil
	} else {
		return s.record(far.ssh(far.runScript(s.Command), detached), stop)
	}
}

func (s Setup) record(setup *exec.Cmd, stop *process.Stop) error {
	log, err := s.Log()
	if err == nil {
		err = s.failure(s.watch(setup, log, stop), log.Name())
		return errors.Join(err, log.Close())
	} else {
		return err
	}
}

func (s Setup) failure(code int, log string) error {
	if code == 0 {
		return nil
	} else {
		return setupFailure{code: code, log: log}
	}
}

type setupFailure struct {
	code int
	log  string
}

func (f setupFailure) Error() string {
	return fmt.Sprintf("the remote setup exited %d", f.code)
}

func (s Setup) watch(setup *exec.Cmd, log io.Writer, stop *process.Stop) int {
	reader, startErr := stop.StartPiped(setup)
	process.Complain(transcript.Quiet(reader, log, s.Display, s.Notes, "Setting up with "+s.Command))
	return process.Wait(setup, startErr)
}
