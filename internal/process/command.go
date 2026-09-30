// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package process

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
)

func Bash(command string) *exec.Cmd {
	shell := exec.Command("bash", "-o", "pipefail", "-c", command)
	shell.Stdin = os.Stdin
	return shell
}

func Run(shell *exec.Cmd, stop *Stop) int {
	shell.Stdout, shell.Stderr = os.Stdout, os.Stderr
	return Wait(shell, stop.Start(shell))
}

func Wait(shell *exec.Cmd, startErr error) int {
	var exit *exec.ExitError

	if startErr != nil {
		Complain(startErr)
		return 127
	} else if err := shell.Wait(); errors.As(err, &exit) {
		return code(exit.ProcessState)
	} else {
		return 0
	}
}

func code(state *os.ProcessState) int {
	if status, _ := state.Sys().(syscall.WaitStatus); status.Signaled() {
		return 128 + int(status.Signal())
	} else {
		return state.ExitCode()
	}
}

func Outcome(code int, failed error) int {
	if code == 0 && failed != nil {
		return 2
	} else {
		return code
	}
}
