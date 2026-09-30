// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package transcript

import (
	"errors"
	"os"
	"os/exec"

	"github.com/thehale/preflight/internal/process"
)

func Run(session string, shell *exec.Cmd, stop *process.Stop) int {
	reader, writer, _ := os.Pipe()
	shell.Stdout, shell.Stderr = writer, writer

	startErr := stop.Start(shell)
	captureErr := errors.Join(writer.Close(), Capture(session, reader), reader.Close())
	process.Complain(captureErr)
	return process.Outcome(process.Wait(shell, startErr), captureErr)
}
